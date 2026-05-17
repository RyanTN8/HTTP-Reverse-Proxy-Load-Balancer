package main

import (
  "net/http"
  "net/http/httputil"
  "net/url"
  "sync"
  "sync/atomic"
)

type Backend struct {
  URL         *url.URL
  Weight      int
  proxy       *httputil.ReverseProxy
  alive       bool
  mu          sync.RWMutex
  activeConns int64
}

func newBackend(rawURL string, weight int) (*Backend, error) {
  u, err := url.Parse(rawURL)
  if err != nil {
    return nil, err
  }
  if weight <= 0 {
    weight = 1
  }
  rp := httputil.NewSingleHostReverseProxy(u)
  base := rp.Director
  rp.Director = func(req *http.Request) {
    base(req)
    req.Header.Set("X-Forwarded-Host", req.Host)
    req.Host = u.Host
  }
  // Suppress the default "http: proxy error" log — retry logic in
  // proxyHandler logs at the right level after deciding whether to retry.
  rp.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, _ error) {
    w.WriteHeader(http.StatusBadGateway)
  }
  return &Backend{
    URL:    u,
    Weight: weight,
    proxy:  rp,
    alive:  true,
  }, nil
}

func (b *Backend) isAlive() bool {
  b.mu.RLock()
  defer b.mu.RUnlock()
  return b.alive
}

func (b *Backend) setAlive(v bool) {
  b.mu.Lock()
  b.alive = v
  b.mu.Unlock()
}

func (b *Backend) addConn(delta int64) { atomic.AddInt64(&b.activeConns, delta) }
func (b *Backend) connCount() int64    { return atomic.LoadInt64(&b.activeConns) }

func (b *Backend) ServeHTTP(w http.ResponseWriter, r *http.Request) {
  b.proxy.ServeHTTP(w, r)
}
