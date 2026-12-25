// Finds the domain names of an IP address.
//
//	go run ./examples/iptodomain 8.8.8.8
package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

// lookupDomains returns the domain names of an IP address.
func lookupDomains(ip string) ([]string, error) {
	names, err := net.LookupAddr(ip)
	if err != nil {
		return nil, fmt.Errorf("could not find a domain for %q: %w", ip, err)
	}
	return cleanNames(names), nil
}

// cleanNames removes the dot that DNS puts at the end of full names:
// "dns.google." becomes "dns.google".
func cleanNames(names []string) []string {
	var clean []string
	for _, name := range names {
		clean = append(clean, strings.TrimSuffix(name, "."))
	}
	return clean
}

func main() {
	// The first argument is used as the IP address.
	ip := "8.8.8.8"
	if len(os.Args) > 1 {
		ip = os.Args[1]
	}

	domains, err := lookupDomains(ip)
	if err != nil {
		log.Fatal(err)
	}
	for _, domain := range domains {
		fmt.Println(domain)
	}
}
