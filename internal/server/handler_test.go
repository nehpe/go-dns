package server

import (
	"net"
	"testing"

	"github.com/miekg/dns"
)

func TestHandleReturnFixedA(t *testing.T) {
	addr, cleanup := startTestServer(t, dns.HandlerFunc(Handle))
	defer cleanup()

	q := new(dns.Msg)
	q.SetQuestion(dns.Fqdn("anything.test"), dns.TypeA)

	resp, _, err := new(dns.Client).Exchange(q, addr)
	if err != nil {
		t.Fatalf("exchange: %v", err)
	}

	if len(resp.Answer) != 1 {
		t.Fatalf("answers = %d, want 1", len(resp.Answer))
	}
	a, ok := resp.Answer[0].(*dns.A)
	if !ok {
		t.Fatalf("answer type = %T, want *dns.A", resp.Answer[0])
	}
	if !a.A.Equal(net.ParseIP("127.0.0.1")) {
		t.Fatalf("A = %v, want 127.0.0.1", a.A)
	}
	if a.Hdr.Ttl != 60 {
		t.Fatalf("ttl = %d, want 60", a.Hdr.Ttl)
	}
}
