package main

import (
	"log"

	"github.com/miekg/dns"
	"ninja.tngl.sh/go-dns/internal/server"
)

func main() {
	h := dns.HandlerFunc(server.Handle)

	srv := server.New(":8053", h)
	log.Println("DNS server listening on :8053 (udp)")
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
