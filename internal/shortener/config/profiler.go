package config

import (
	"net"
	"net/http"
	"time"
)

type ProfilerConfig struct {
	Enabled bool   `env:"PROFILER_ENABLED"`
	Port    string `env:"PROFILER_PORT"`
	Host    string `env:"PROFILER_HOST"`
}

func (c *ProfilerConfig) Addr() string {
	if !c.Enabled {
		return ""
	}
	return net.JoinHostPort(c.Host, c.Port)
}

func (c *ProfilerConfig) Server() *http.Server {
	if !c.Enabled {
		return nil
	}
	return &http.Server{
		Addr:              c.Addr(),
		ReadHeaderTimeout: 5 * time.Second, //nolint: mnd
	}
}
