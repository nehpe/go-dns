package server

import (
	"net"

	"github.com/miekg/dns"
)

// fixedIP is the placeholder answer for every query
var fixedIP = net.ParseIP("127.0.0.1").To4()

// Handle answers every query with a single fixed A record.
func Handle(w dns.ResponseWriter, r *dns.Msg) {
	m := new(dns.Msg)
	m.SetReply(r)

	if len(r.Question) > 0 && r.Question[0].Qtype == dns.TypeA {
		m.Answer = append(m.Answer, &dns.A{
			Hdr: dns.RR_Header{
				Name:   r.Question[0].Name,
				Rrtype: dns.TypeA,
				Class:  dns.ClassINET,
				Ttl:    60,
			},
			A: fixedIP,
		})
	}

	_ = w.WriteMsg(m)
}
