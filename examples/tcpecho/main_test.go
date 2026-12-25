package main

import (
	"net"
	"testing"
)

// startServer runs a server for one test and returns its address.
func startServer(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	go serve(listener)
	return listener.Addr().String()
}

func TestSendsMessageBack(t *testing.T) {
	address := startServer(t)
	for _, message := range []string{"Salom", "", "oʻzbekcha matn"} {
		got, err := send(address, message)
		if err != nil || got != message {
			t.Errorf("send(%q): got %q and error %v", message, got, err)
		}
	}
}

func TestServesSeveralClientsAtOnce(t *testing.T) {
	address := startServer(t)

	// This client connects first and stays silent. The others must not wait for it.
	silent, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	defer silent.Close()

	if got, err := send(address, "Salom"); err != nil || got != "Salom" {
		t.Errorf("got %q and error %v while another client is connected", got, err)
	}
}
