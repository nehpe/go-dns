// Package server wraps a miekg/dns UDP server with a small lifecycle API.
package server

import "github.com/miekg/dns"

// Server is a thin wrapper around *dns.Server (UDP only for now).
type Server struct {
	udp *dns.Server
}

// New binds nothing yet; it just configures the server.
func New(addr string, h dns.Handler) *Server {
	return &Server{
		udp: &dns.Server{Addr: addr, Net: "udp", Handler: h},
	}
}

func (s *Server) ListenAndServe() error { return s.udp.ListenAndServe() }
func (s *Server) Shutdown() error       { return s.udp.Shutdown() }
