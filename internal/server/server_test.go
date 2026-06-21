package server

import (
	"net"
	"testing"

	"github.com/miekg/dns"
)

// startTestServer runs h on a random UDP port and returns its address plus a
// cleanup func. It blocks until the server is actually listening.
func startTestServer(t *testing.T, h dns.Handler) (addr string, cleanup func()) {
	t.Helper()

	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	started := make(chan struct{})
	srv := &dns.Server{
		PacketConn:        pc,
		Handler:           h,
		NotifyStartedFunc: func() { close(started) },
	}

	go func() {
		// ActivateAndServe uses the PacketConn we already opened.
		if err := srv.ActivateAndServe(); err != nil {
			t.Logf("server exited: %v", err)
		}
	}()

	<-started // wait until it's ready
	return pc.LocalAddr().String(), func() { _ = srv.Shutdown() }
}

func TestServerResponds(t *testing.T) {
	h := dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {
		m := new(dns.Msg)
		m.SetReply(r) // copies ID + question, sets response bit
		_ = w.WriteMsg(m)
	})

	addr, cleanup := startTestServer(t, h)
	defer cleanup()

	q := new(dns.Msg)
	q.SetQuestion(dns.Fqdn("smoke.test"), dns.TypeA)

	c := new(dns.Client)
	resp, _, err := c.Exchange(q, addr)
	if err != nil {
		t.Fatalf("exchange: %v", err)
	}

	if resp.Rcode != dns.RcodeSuccess {
		t.Fatalf("rcode = %d, want %d", resp.Rcode, dns.RcodeSuccess)
	}
}
