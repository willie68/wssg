package config

import "testing"

func TestNormalizeBasepath(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{in: "", want: "/"},
		{in: "/", want: "/"},
		{in: "demo", want: "/demo/"},
		{in: "/demo", want: "/demo/"},
		{in: "demo/", want: "/demo/"},
		{in: "/demo/", want: "/demo/"},
		{in: "  /blog/docs  ", want: "/blog/docs/"},
	}
	for _, tt := range tests {
		got := NormalizeBasepath(tt.in)
		if got != tt.want {
			t.Errorf("NormalizeBasepath(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestJoinBasepath(t *testing.T) {
	tests := []struct {
		base string
		elem string
		want string
	}{
		{base: "/", elem: "index.html", want: "/index.html"},
		{base: "/", elem: "gallery/", want: "/gallery/"},
		{base: "/demo/", elem: "index.html", want: "/demo/index.html"},
		{base: "demo", elem: "blog/blog1.html", want: "/demo/blog/blog1.html"},
		{base: "/demo/", elem: "_refresh", want: "/demo/_refresh"},
	}
	for _, tt := range tests {
		got := JoinBasepath(tt.base, tt.elem)
		if got != tt.want {
			t.Errorf("JoinBasepath(%q, %q) = %q, want %q", tt.base, tt.elem, got, tt.want)
		}
	}
}

func TestJoinSitePath(t *testing.T) {
	tests := []struct {
		base string
		path string
		want string
	}{
		{base: "/demo/", path: "/index.html", want: "/demo/index.html"},
		{base: "/demo/", path: "/images/logo.png", want: "/demo/images/logo.png"},
		{base: "/", path: "/images/logo.png", want: "/images/logo.png"},
		{base: "/demo/", path: "https://example.com/x", want: "https://example.com/x"},
		{base: "/demo/", path: "mailto:info@example.com", want: "mailto:info@example.com"},
	}
	for _, tt := range tests {
		got := JoinSitePath(tt.base, tt.path)
		if got != tt.want {
			t.Errorf("JoinSitePath(%q, %q) = %q, want %q", tt.base, tt.path, got, tt.want)
		}
	}
}
