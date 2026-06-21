package main

import (
	"log"

	"github.com/miekg/dns"
	"ninja.tngl.sh/go-dns/internal/server"
)

func main() {
	h := dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {
		m := new(dns.Msg)
		m.SetReply(r)
		_ = w.WriteMsg(m)
	})

	srv := server.New(":5353", h)
	log.Println("DNS server listening on :5353 (udp)")
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
