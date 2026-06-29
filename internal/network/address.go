package network

import (
	"errors"
	"net"
	"strconv"
)

func AdvertisedHost(override string) (string, error) {
	if override != "" {
		return override, nil
	}

	var routed net.IP
	if conn, err := net.Dial("udp4", "8.8.8.8:80"); err == nil {
		routed = conn.LocalAddr().(*net.UDPAddr).IP
		_ = conn.Close()
	}

	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", err
	}
	ips := make([]net.IP, 0, len(addrs))
	for _, addr := range addrs {
		switch value := addr.(type) {
		case *net.IPNet:
			ips = append(ips, value.IP)
		case *net.IPAddr:
			ips = append(ips, value.IP)
		}
	}
	ip, err := chooseAdvertisedIP("", routed, ips)
	if err != nil {
		return "", err
	}
	return ip.String(), nil
}

func chooseAdvertisedIP(override string, routed net.IP, interfaces []net.IP) (net.IP, error) {
	if override != "" {
		ip := net.ParseIP(override)
		if ip == nil {
			return nil, errors.New("advertised host override is not an IP address")
		}
		return ip, nil
	}
	if isPrivateIPv4(routed) {
		return routed, nil
	}
	for _, ip := range interfaces {
		if isPrivateIPv4(ip) {
			return ip, nil
		}
	}
	if ip := usableIPv4(routed); ip != nil {
		return ip, nil
	}
	for _, ip := range interfaces {
		if ip = usableIPv4(ip); ip != nil {
			return ip, nil
		}
	}
	return nil, errors.New("no usable IPv4 address found")
}

func Listen(host string, port int) (net.Listener, error) {
	return net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
}

func isPrivateIPv4(ip net.IP) bool {
	ip = usableIPv4(ip)
	return ip != nil && ip.IsPrivate()
}

func usableIPv4(ip net.IP) net.IP {
	ip = ip.To4()
	if ip == nil || ip.IsLoopback() || ip.IsUnspecified() || ip.IsMulticast() {
		return nil
	}
	return ip
}
