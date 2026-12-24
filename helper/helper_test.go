package helper

import (
	"context"
	"net"
	"testing"
)

func TestIsPublicIP(t *testing.T) {
	cases := []struct {
		address string
		public  bool
	}{
		{"8.8.8.8", true},
		{"1.1.1.1", true},
		{"127.0.0.1", false},
		{"10.0.0.1", false},
		{"172.16.0.1", false},
		{"192.168.1.1", false},
		{"169.254.1.1", false},
		{"100.64.0.1", false},
		{"::1", false},
		{"fc00::1", false},
	}
	for _, c := range cases {
		t.Run(c.address, func(t *testing.T) {
			if got := IsPublicIP(net.ParseIP(c.address)); got != c.public {
				t.Fatalf("IsPublicIP(%q) = %v; want %v", c.address, got, c.public)
			}
		})
	}
}

func TestValidateOutboundURLRejectsPrivateTargets(t *testing.T) {
	addresses := []string{
		"http://127.0.0.1/",
		"http://10.0.0.1/",
		"http://[::1]/",
		"http://user:pass@8.8.8.8/",
	}
	for _, address := range addresses {
		t.Run(address, func(t *testing.T) {
			if _, err := ValidateOutboundURL(context.Background(), address); err == nil {
				t.Fatalf("ValidateOutboundURL(%q) returned nil error", address)
			}
		})
	}
}

func TestValidateOutboundURLAcceptsPublicIP(t *testing.T) {
	parsed, err := ValidateOutboundURL(context.Background(), "https://8.8.8.8/")
	if err != nil {
		t.Fatalf("ValidateOutboundURL() error = %v", err)
	}
	if parsed.Hostname() != "8.8.8.8" {
		t.Fatalf("Hostname() = %q; want 8.8.8.8", parsed.Hostname())
	}
}
