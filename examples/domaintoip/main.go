// Finds the IP addresses of a domain.
//
//	go run ./examples/domaintoip go.dev
package main

import (
	"fmt"
	"log"
	"net"
	"os"
)

// lookupIPs returns the IP addresses of a domain. A big site like google.com
// has many servers, so its addresses can change from one lookup to the next.
func lookupIPs(domain string) ([]string, error) {
	ips, err := net.LookupHost(domain)
	if err != nil {
		return nil, fmt.Errorf("could not find the IP of %q: %w", domain, err)
	}
	return ips, nil
}

func main() {
	// The first argument is used as the domain.
	domain := "google.com"
	if len(os.Args) > 1 {
		domain = os.Args[1]
	}

	ips, err := lookupIPs(domain)
	if err != nil {
		log.Fatal(err)
	}
	for _, ip := range ips {
		fmt.Println(ip)
	}
}
