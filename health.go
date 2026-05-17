package main

import (
  "log"
  "net/http"
  "net/url"
  "time"
)

type healthChecker struct {
  backends []*Backend
  interval time.Duration
  path     string
  client   *http.Client
  quit     chan struct{}
}

func newHealthChecker(backends []*Backend, interval time.Duration, path string) *healthChecker {
  return &healthChecker{
    backends: backends,
    interval: interval,
    path:     path,
    client:   &http.Client{Timeout: 5 * time.Second},
    quit:     make(chan struct{}),
  }
}

func (hc *healthChecker) start() { go hc.run() }

func (hc *healthChecker) run() {
  hc.checkAll()
  t := time.NewTicker(hc.interval)
  defer t.Stop()
  for {
    select {
    case <-t.C:
      hc.checkAll()
    case <-hc.quit:
      return
    }
  }
}

func (hc *healthChecker) checkAll() {
  for _, b := range hc.backends {
    go hc.check(b)
  }
}

func (hc *healthChecker) check(b *Backend) {
  u := &url.URL{Scheme: b.URL.Scheme, Host: b.URL.Host, Path: hc.path}
  resp, err := hc.client.Get(u.String())
  if err != nil || resp.StatusCode >= 500 {
    if b.isAlive() {
      log.Printf("[health] %s DOWN", b.URL.Host)
      b.setAlive(false)
    }
    return
  }
  resp.Body.Close()
  if !b.isAlive() {
    log.Printf("[health] %s UP", b.URL.Host)
    b.setAlive(true)
  }
}

func (hc *healthChecker) stop() { close(hc.quit) }
