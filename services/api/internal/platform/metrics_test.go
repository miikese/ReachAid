package platform

import (
	"net/http/httptest"
	"testing"
)

func TestForwardedAddressesOnlyFromApprovedProxy(t *testing.T) {
	s := &Server{Config: Config{TrustedProxyCIDRs: []string{"127.0.0.1/32", "10.0.0.0/24"}}}
	r := httptest.NewRequest("GET", "http://example.test", nil)
	r.RemoteAddr = "192.0.2.10:1234"
	r.Header.Set("X-Forwarded-For", "198.51.100.10")
	if s.clientIP(r) != "192.0.2.10" {
		t.Fatal("untrusted forwarding accepted")
	}
	r.RemoteAddr = "127.0.0.1:1234"
	r.Header.Set("X-Forwarded-For", "198.51.100.10, 10.0.0.1")
	if s.clientIP(r) != "198.51.100.10" {
		t.Fatal("trusted chain not resolved")
	}
	r.Header.Set("X-Forwarded-For", "198.51.100.10, 203.0.113.4")
	if s.clientIP(r) != "203.0.113.4" {
		t.Fatal("spoofed address before untrusted proxy accepted")
	}
}
