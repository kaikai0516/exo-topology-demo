package network

import (
	"net"
	"testing"
)

func TestChooseAdvertisedIPPrefersRoutedPrivateIPv4(t *testing.T) {
	got, err := chooseAdvertisedIP("", net.ParseIP("192.168.4.8"), []net.IP{
		net.ParseIP("10.0.0.2"),
	})
	if err != nil || got.String() != "192.168.4.8" {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestChooseAdvertisedIPFallsBackToPrivateInterface(t *testing.T) {
	got, err := chooseAdvertisedIP("", net.ParseIP("127.0.0.1"), []net.IP{
		net.ParseIP("8.8.8.8"),
		net.ParseIP("172.16.2.3"),
	})
	if err != nil || got.String() != "172.16.2.3" {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestChooseAdvertisedIPAcceptsHostnameOverride(t *testing.T) {
	got, err := AdvertisedHost("demo.local")
	if err != nil || got != "demo.local" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestListenWithZeroPortAllocatesPort(t *testing.T) {
	listener, err := Listen("", 0)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if listener.Addr().(*net.TCPAddr).Port == 0 {
		t.Fatal("operating system did not allocate a port")
	}
}
