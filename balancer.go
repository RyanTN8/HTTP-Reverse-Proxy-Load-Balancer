package main

import (
  "errors"
  "hash/fnv"
  "net"
  "net/http"
  "sync/atomic"
)

var errNoBackends = errors.New("no healthy backends")

type Balancer interface {
  Next(r *http.Request) (*Backend, error)
}

func alivePool(pool []*Backend) []*Backend {
  alive := make([]*Backend, 0, len(pool))
  for _, b := range pool {
    if b.isAlive() {
      alive = append(alive, b)
    }
  }
  return alive
}

// roundRobin expands each backend by its weight, then cycles atomically.
// A backend with weight 2 gets twice as many slots as weight 1.
type roundRobin struct {
  pool    []*Backend
  counter uint64
}

func newRoundRobin(backends []*Backend) *roundRobin {
  var pool []*Backend
  for _, b := range backends {
    for i := 0; i < b.Weight; i++ {
      pool = append(pool, b)
    }
  }
  return &roundRobin{pool: pool}
}

func (rr *roundRobin) Next(_ *http.Request) (*Backend, error) {
  alive := alivePool(rr.pool)
  if len(alive) == 0 {
    return nil, errNoBackends
  }
  i := atomic.AddUint64(&rr.counter, 1) - 1
  return alive[i%uint64(len(alive))], nil
}

// leastConnections routes each request to the alive backend with the
// fewest in-flight connections.
type leastConnections struct {
  backends []*Backend
}

func newLeastConnections(backends []*Backend) *leastConnections {
  return &leastConnections{backends: backends}
}

func (lc *leastConnections) Next(_ *http.Request) (*Backend, error) {
  var best *Backend
  for _, b := range lc.backends {
    if !b.isAlive() {
      continue
    }
    if best == nil || b.connCount() < best.connCount() {
      best = b
    }
  }
  if best == nil {
    return nil, errNoBackends
  }
  return best, nil
}

// ipHash routes the same client IP to the same backend consistently,
// providing sticky sessions without cookies.
type ipHash struct {
  backends []*Backend
}

func newIPHash(backends []*Backend) *ipHash {
  return &ipHash{backends: backends}
}

func (ih *ipHash) Next(r *http.Request) (*Backend, error) {
  alive := alivePool(ih.backends)
  if len(alive) == 0 {
    return nil, errNoBackends
  }
  ip, _, err := net.SplitHostPort(r.RemoteAddr)
  if err != nil {
    ip = r.RemoteAddr
  }
  h := fnv.New32a()
  h.Write([]byte(ip))
  return alive[h.Sum32()%uint32(len(alive))], nil
}
