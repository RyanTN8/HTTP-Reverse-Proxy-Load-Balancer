package main

import (
  "context"
  "flag"
  "log"
  "net/http"
  "os"
  "os/signal"
  "syscall"
  "time"
)

func newBalancer(algorithm string, backends []*Backend) Balancer {
  switch algorithm {
  case "least-connections":
    return newLeastConnections(backends)
  case "ip-hash":
    return newIPHash(backends)
  default:
    return newRoundRobin(backends)
  }
}

func main() {
  configPath := flag.String("config", "config.json", "path to config file")
  flag.Parse()

  cfg, err := loadConfig(*configPath)
  if err != nil {
    log.Fatalf("load config: %v", err)
  }

  var allBackends []*Backend
  routes := make([]route, 0, len(cfg.Routes))

  for _, rc := range cfg.Routes {
    backends := make([]*Backend, 0, len(rc.Backends))
    for _, bc := range rc.Backends {
      b, err := newBackend(bc.URL, bc.Weight)
      if err != nil {
        log.Fatalf("invalid backend %q: %v", bc.URL, err)
      }
      backends = append(backends, b)
    }
    allBackends = append(allBackends, backends...)
    routes = append(routes, route{
      path: rc.Path,
      lb:   newBalancer(rc.Algorithm, backends),
    })
  }

  hc := newHealthChecker(allBackends, cfg.HealthCheckInterval.Duration, cfg.HealthCheckPath)
  hc.start()

  handler := logMiddleware(newProxyHandler(routes))
  var servers []*http.Server

  httpSrv := &http.Server{Addr: cfg.Listen, Handler: handler}
  servers = append(servers, httpSrv)
  go func() {
    log.Printf("proxy listening on %s (%d route(s))", cfg.Listen, len(routes))
    if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
      log.Fatalf("http server: %v", err)
    }
  }()

  if cfg.TLSListen != "" {
    tlsSrv := &http.Server{Addr: cfg.TLSListen, Handler: handler}
    servers = append(servers, tlsSrv)
    go func() {
      log.Printf("proxy TLS listening on %s", cfg.TLSListen)
      if err := tlsSrv.ListenAndServeTLS(cfg.TLSCert, cfg.TLSKey); err != nil && err != http.ErrServerClosed {
        log.Fatalf("tls server: %v", err)
      }
    }()
  }

  sig := make(chan os.Signal, 1)
  signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
  <-sig

  log.Println("shutting down")
  hc.stop()
  ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
  defer cancel()
  for _, srv := range servers {
    if err := srv.Shutdown(ctx); err != nil {
      log.Printf("shutdown: %v", err)
    }
  }
}
