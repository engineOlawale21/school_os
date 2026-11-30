package main

import "testing"

func TestParseSMTPAddressAllowsOnlyLoopback(t *testing.T) {
	for _, address := range []string{"127.0.0.1:1025", "[::1]:1025"} {
		if _, err := parseSMTPAddress(address); err != nil {
			t.Fatalf("rejected local SMTP sink %q: %v", address, err)
		}
	}
	for _, address := range []string{"localhost:1025", "192.0.2.1:1025", "127.0.0.1:0", "127.0.0.1:65536"} {
		if _, err := parseSMTPAddress(address); err == nil {
			t.Fatalf("accepted non-local SMTP destination %q", address)
		}
	}
}
