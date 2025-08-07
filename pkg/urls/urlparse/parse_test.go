package urlparse

import (
	"net/url"
	"testing"
)

func compareURL(t *testing.T, got, want *url.URL) {
	if got.Scheme != want.Scheme {
		t.Errorf("Scheme = %v, want %v", got.Scheme, want.Scheme)
	}
	if got.Host != want.Host {
		t.Errorf("Host = %v, want %v", got.Host, want.Host)
	}
	if got.Path != want.Path {
		t.Errorf("Path = %v, want %v", got.Path, want.Path)
	}
	if got.RawQuery != want.RawQuery {
		t.Errorf("RawQuery = %v, want %v", got.RawQuery, want.RawQuery)
	}
	if got.Fragment != want.Fragment {
		t.Errorf("Fragment = %v, want %v", got.Fragment, want.Fragment)
	}
	if got.Opaque != want.Opaque {
		t.Errorf("Opaque = %v, want %v", got.Opaque, want.Opaque)
	}
	if got.User == nil && want.User != nil ||
		got.User != nil && want.User == nil {
		t.Errorf("User = %v, want %v", got.User, want.User)
	} else if got.User != nil && want.User != nil && *got.User != *want.User {
		t.Errorf("User = %v, want %v", got.User, want.User)
	}
	if got.ForceQuery != want.ForceQuery {
		t.Errorf("ForceQuery = %v, want %v", got.ForceQuery, want.ForceQuery)
	}
	if got.RawPath != want.RawPath {
		t.Errorf("RawPath = %v, want %v", got.RawPath, want.RawPath)
	}
}

func TestParse(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		input   string
		want    *url.URL
		wantErr bool
	}{
		{
			name:  "Full URL",
			input: "https://www.example.com/path/to/page?query=string#fragment",
			want: &url.URL{
				Scheme:   "https",
				Host:     "www.example.com",
				Path:     "/path/to/page",
				RawQuery: "query=string",
				Fragment: "fragment",
			},
		},
		{
			name:  "Full URL with port",
			input: "https://www.example.com:8080/path/to/page?query=string#fragment",
			want: &url.URL{
				Scheme:   "https",
				Host:     "www.example.com:8080",
				Path:     "/path/to/page",
				RawQuery: "query=string",
				Fragment: "fragment",
			},
		},
		{
			name:  "Domain without scheme",
			input: "www.example.com",
			want: &url.URL{
				Host: "www.example.com",
			},
		},
		{
			name:  "Mailto URL",
			input: "mailto:user@example.com?subject=Hello&body=World",
			want: &url.URL{
				Scheme:   "mailto",
				RawQuery: "subject=Hello&body=World",
				Opaque:   "user@example.com",
			},
		},
		{
			name:  "Double dot",
			input: "http://hamizronim.co.il",
			want: &url.URL{
				Host:   "hamizronim.co.il",
				Scheme: "http",
			},
		},
		{
			name:  "Relative URL",
			input: "/path",
			want: &url.URL{
				Path: "/path",
			},
		},
		{
			name:  "Host with port",
			input: "example.com:8080",
			want: &url.URL{
				Host: "example.com:8080",
			},
		},
		{
			name:  "URL with user info",
			input: "https://user:password@example.com/secure",
			want: &url.URL{
				Scheme: "https",
				User:   url.UserPassword("user", "password"),
				Host:   "example.com",
				Path:   "/secure",
			},
		},
		{
			name:  "Full URL but without scheme",
			input: "www.example.com/path/to/page?query=string#fragment",
			want: &url.URL{
				Host:     "www.example.com",
				Path:     "/path/to/page",
				RawQuery: "query=string",
				Fragment: "fragment",
			},
		},
		{
			name:  "Full URL with port but without scheme",
			input: "www.example.com:8080/path/to/page?query=string#fragment",
			want: &url.URL{
				Host:     "www.example.com:8080",
				Path:     "/path/to/page",
				RawQuery: "query=string",
				Fragment: "fragment",
			},
		},
		{
			name:  "URL with username only",
			input: "https://user@example.com/path",
			want: &url.URL{
				Scheme: "https",
				User:   url.User("user"),
				Host:   "example.com",
				Path:   "/path",
			},
		},
		{
			name:    "random",
			input:   "aboadoaodqwo",
			wantErr: true,
		},
		{
			name:    "Empty string",
			input:   "",
			wantErr: true,
		},
		{
			name:    "Space in URL",
			input:   "https://example .com/path",
			wantErr: true,
		},
		{
			name:    "Missing host in absolute URL",
			input:   "https:///path",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf(
					"ParseURL() error = %v, wantErr %v, parsed: %+v",
					err,
					tt.wantErr,
					*got,
				)
				return
			}
			if !tt.wantErr {
				if *got != *tt.want {
					compareURL(t, got, tt.want)
				}
			}
		})
	}
}
