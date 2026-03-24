package main

import "testing"

func TestHTTPURLForAddr(t *testing.T) {
	tests := []struct {
		name string
		addr string
		want string
	}{
		{name: "empty", addr: "", want: "http://localhost:8888"},
		{name: "port only", addr: ":8888", want: "http://localhost:8888"},
		{name: "all interfaces", addr: "0.0.0.0:9090", want: "http://localhost:9090"},
		{name: "host port", addr: "127.0.0.1:8080", want: "http://127.0.0.1:8080"},
		{name: "already url", addr: "https://example.com", want: "https://example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := httpURLForAddr(tt.addr); got != tt.want {
				t.Fatalf("httpURLForAddr(%q) = %q, want %q", tt.addr, got, tt.want)
			}
		})
	}
}
