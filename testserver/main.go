package main

import (
  "flag"
  "fmt"
  "log"
  "net/http"
)

func main() {
  port := flag.String("port", "8081", "port to listen on")
  flag.Parse()

  http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "hello from backend :%s (path: %s)\n", *port, r.URL.Path)
  })
  http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
  })

  log.Printf("backend listening on :%s", *port)
  log.Fatal(http.ListenAndServe(":"+*port, nil))
}
