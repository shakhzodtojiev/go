package main

import (
	"fmt"
	"testing"
)

func TestSkipsNetworkAndBroadcastAddresses(t *testing.T) {
	ips, err := usableIPs("192.168.1.0/29")
	if err != nil {
		t.Fatal(err)
	}
	got := fmt.Sprint(ips)
	want := "[192.168.1.1 192.168.1.2 192.168.1.3 192.168.1.4 192.168.1.5 192.168.1.6]"
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestCountsUsableIPs(t *testing.T) {
	tests := []struct {
		network string
		want    int
	}{
		{"192.168.1.0/24", 254},
		{"192.168.1.77/24", 254}, // any address of the network will do
		{"192.168.1.0/31", 2},
		{"192.168.1.0/32", 1},
		{"255.255.255.0/24", 254}, // the last addresses there are
		{"10.0.0.0/16", 65534},
	}
	for _, test := range tests {
		ips, err := usableIPs(test.network)
		if err != nil || len(ips) != test.want {
			t.Errorf("usableIPs(%q): got %d addresses and error %v, want %d", test.network, len(ips), err, test.want)
		}
	}
}

func TestRejectsUnsupportedNetworks(t *testing.T) {
	for _, network := range []string{"", "hello", "192.168.1.0", "192.168.1.0/33", "0.0.0.0/0", "2001:db8::/120"} {
		if _, err := usableIPs(network); err == nil {
			t.Errorf("usableIPs(%q): got no error", network)
		}
	}
}
