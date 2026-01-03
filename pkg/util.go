package util

import (
	"fmt"
	"net"
)

// GetLANIP returns the first non-loopback IPv4 address
func GetLANIP() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", err
	}

	for _, addr := range addrs {
		// Check if it's an IP network
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
			if ipNet.IP.To4() != nil && !isLinkLocal(ipNet.IP) {
				return ipNet.IP.String(), nil
			}
		}
	}
	return "", fmt.Errorf("no LAN IP address found")
}

func isLinkLocal(ip net.IP) bool {
	if ip4 := ip.To4(); ip4 != nil {
		return ip4[0] == 169 && ip4[1] == 254
	}
	return false
}
