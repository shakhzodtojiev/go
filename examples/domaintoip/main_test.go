package main

import (
	"net"
	"testing"
)

// These tests don't need the internet: every computer knows "localhost".

func TestFindsLocalhost(t *testing.T) {
	ips, err := lookupIPs("localhost")
	if err != nil {
		t.Fatal(err)
	}
	if len(ips) == 0 {
		t.Fatal("got no addresses")
	}
	for _, ip := range ips {
		if !net.ParseIP(ip).IsLoopback() {
			t.Errorf("got %s, want an address of this computer", ip)
		}
	}
}

func TestReportsUnknownDomain(t *testing.T) {
	if ips, err := lookupIPs("not a domain"); err == nil {
		t.Errorf("got %v and no error", ips)
	}
}
