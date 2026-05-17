package main

import (
  "bytes"
  "log"
  "net/http"
  "sort"
  "strings"
)

// responseBuffer captures a backend's full response before committing
// anything to the real writer, so a failed attempt can be discarded and
// retried on a different backend.
type responseBuffer struct {
  header http.Header
  code   int
  body   bytes.Buffer
}

func newResponseBuffer() *responseBuffer {
  return &responseBuffer{header: make(http.Header), code: http.StatusOK}
}

func (rb *responseBuffer) Header() http.Header         { return rb.header }
func (rb *responseBuffer) WriteHeader(code int)        { rb.code = code }
func (rb *responseBuffer) Write(b []byte) (int, error) { return rb.body.Write(b) }

func (rb *responseBuffer) flushTo(w http.ResponseWriter) {
  for k, vs := range rb.header {
    for _, v := range vs {
      w.Header().Add(k, v)
    }
  }
  w.WriteHeader(rb.code)
  rb.body.WriteTo(w)
}

type route struct {
  path string
  lb   Balancer
}

type proxyHandler struct {
  routes []route // sorted longest-path first for correct prefix matching
}

func newProxyHandler(routes []route) *proxyHandler {
  sorted := make([]route, len(routes))
  copy(sorted, routes)
  sort.Slice(sorted, func(i, j int) bool {
    return len(sorted[i].path) > len(sorted[j].path)
  })
  return &proxyHandler{routes: sorted}
}

// pathMatches avoids /api matching /apifoo by requiring a slash boundary.
func pathMatches(routePath, reqPath string) bool {
  if routePath == "/" {
    return true
  }
  return reqPath == routePath || strings.HasPrefix(reqPath, routePath+"/")
}

// retriable reports whether the request can safely be sent to another
// backend. Requests with bodies are not retriable because the body is
// consumed on the first attempt and cannot be re-read.
func retriable(r *http.Request) bool {
  switch r.Method {
  case http.MethodGet, http.MethodHead, http.MethodOptions:
    return true
  }
  return r.Body == nil || r.Body == http.NoBody
}

const maxRetries = 3

func (h *proxyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
  var lb Balancer
  for _, rt := range h.routes {
    if pathMatches(rt.path, r.URL.Path) {
      lb = rt.lb
      break
    }
  }
  if lb == nil {
    http.Error(w, "not found", http.StatusNotFound)
    return
  }

  attempts := maxRetries
  if !retriable(r) {
    attempts = 1
  }

  tried := make(map[*Backend]struct{})
  for i := 0; i < attempts; i++ {
    b, err := lb.Next(r)
    if err != nil {
      http.Error(w, "service unavailable", http.StatusServiceUnavailable)
      return
    }
    if _, seen := tried[b]; seen {
      break // cycled back — all alive backends exhausted
    }
    tried[b] = struct{}{}

    b.addConn(1)
    buf := newResponseBuffer()
    b.ServeHTTP(buf, r)
    b.addConn(-1)

    if buf.code < 500 {
      buf.flushTo(w)
      return
    }
    log.Printf("retry: %s returned %d, trying another backend", b.URL.Host, buf.code)
  }

  http.Error(w, "service unavailable", http.StatusServiceUnavailable)
}
