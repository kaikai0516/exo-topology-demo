package main

import "testing"

func TestParseServerRequiresHTTPURL(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
		ok   bool
	}{
		{name: "missing", args: nil},
		{name: "unsupported scheme", args: []string{"--server", "ftp://center"}, ok: false},
		{name: "missing host", args: []string{"--server", "http://"}, ok: false},
		{name: "http", args: []string{"--server", "http://10.0.0.8:43127/"}, want: "http://10.0.0.8:43127", ok: true},
		{name: "https", args: []string{"--server=https://center.example"}, want: "https://center.example", ok: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseServer(test.args)
			if (err == nil) != test.ok {
				t.Fatalf("parseServer() error=%v, want success=%v", err, test.ok)
			}
			if got != test.want {
				t.Fatalf("got %q want %q", got, test.want)
			}
		})
	}
}
