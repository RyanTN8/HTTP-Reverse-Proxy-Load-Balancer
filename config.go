package main

import (
  "encoding/json"
  "os"
  "time"
)

type duration struct{ time.Duration }

func (d *duration) UnmarshalJSON(b []byte) error {
  var s string
  if err := json.Unmarshal(b, &s); err != nil {
    return err
  }
  v, err := time.ParseDuration(s)
  d.Duration = v
  return err
}

type backendConfig struct {
  URL    string `json:"url"`
  Weight int    `json:"weight"`
}

type routeConfig struct {
  Path      string          `json:"path"`
  Algorithm string          `json:"algorithm"`
  Backends  []backendConfig `json:"backends"`
}

type Config struct {
  Listen              string        `json:"listen"`
  TLSListen           string        `json:"tls_listen"`
  TLSCert             string        `json:"tls_cert"`
  TLSKey              string        `json:"tls_key"`
  HealthCheckInterval duration      `json:"health_check_interval"`
  HealthCheckPath     string        `json:"health_check_path"`
  Routes              []routeConfig `json:"routes"`
}

func loadConfig(path string) (*Config, error) {
  f, err := os.Open(path)
  if err != nil {
    return nil, err
  }
  defer f.Close()

  cfg := &Config{
    Listen:              ":9090",
    HealthCheckInterval: duration{10 * time.Second},
    HealthCheckPath:     "/health",
  }
  if err := json.NewDecoder(f).Decode(cfg); err != nil {
    return nil, err
  }
  return cfg, nil
}
