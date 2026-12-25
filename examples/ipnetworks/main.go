// Lists the addresses that devices in a network can use.
//
//	go run ./examples/ipnetworks 192.168.1.0/29
package main

import (
	"fmt"
	"log"
	"net/netip"
	"os"
)

// usableIPs returns the usable addresses of an IPv4 network like "192.168.1.0/29".
func usableIPs(network string) ([]netip.Addr, error) {
	prefix, err := netip.ParsePrefix(network)
	if err != nil {
		return nil, err
	}
	// A /16 network has 65,536 addresses. Bigger ones could take up too much memory.
	if !prefix.Addr().Is4() || prefix.Bits() < 16 {
		return nil, fmt.Errorf("%s: only IPv4 networks from /16 to /32 are supported", network)
	}

	prefix = prefix.Masked() // 192.168.1.77/29 becomes 192.168.1.72/29
	var ips []netip.Addr
	for ip := prefix.Addr(); prefix.Contains(ip); ip = ip.Next() {
		ips = append(ips, ip)
	}

	// The first address stands for the network itself and the last one is for
	// broadcast. Only /31 and /32 networks are too small to set them aside.
	if prefix.Bits() < 31 {
		ips = ips[1 : len(ips)-1]
	}
	return ips, nil
}

func main() {
	// The first argument is used as the network.
	network := "192.168.1.0/29"
	if len(os.Args) > 1 {
		network = os.Args[1]
	}

	ips, err := usableIPs(network)
	if err != nil {
		log.Fatal(err)
	}
	for _, ip := range ips {
		fmt.Println(ip)
	}
	fmt.Println("Number of usable IPs:", len(ips))
}
