package urls

import (
	"net/url"
	"testing"

	"gotest.tools/assert"
)

func TestIsUseful(t *testing.T) {
	type args struct {
		cu      ScrapedURL
		hostURL url.URL
	}
	anchor := "Apple"
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "Simple test",
			args: args{
				cu: ScrapedURL{
					URL:        "https://www.apple.com/us/search",
					Type:       "href",
					TagName:    "a",
					AnchorText: &anchor,
				},
				hostURL: url.URL{Host: "www.apple.com", Scheme: "https"},
			},
			want: true,
		},
		{
			name: "URL is not useful, no type",
			args: args{
				cu: ScrapedURL{
					URL:  "https://www.apple.com/us/search",
					Type: "",
				},
				hostURL: url.URL{Host: "www.apple.com", Scheme: "https"},
			},
		},
		{
			"URL is useful and different only by www and scheme",
			args{
				cu: ScrapedURL{
					URL:        "https://www.apple.com/us/search",
					Type:       "href",
					TagName:    "a",
					AnchorText: &anchor,
				},
				hostURL: url.URL{Host: "apple.com", Scheme: "http"},
			},
			true,
		},
		{
			"URL is not useful, not subdomain",
			args{
				cu: ScrapedURL{
					URL:  "https://www.apple.com/us/search",
					Type: "href",
				},
				hostURL: url.URL{Host: "www.google.com", Scheme: "https"},
			},
			false,
		},
		{
			"URL is not useful, same domain, but not subdomain",
			args{
				cu: ScrapedURL{
					URL:  "https://www.apple.com/us/search",
					Type: "href",
				},
				hostURL: url.URL{Host: "locate.apple.com", Scheme: "https"},
			},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsUseful(tt.args.cu, tt.args.hostURL); got != tt.want {
				t.Errorf(
					"test %s: IsUseful() = %v, want %v",
					tt.name,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestIsSubdomainOfDomain(t *testing.T) {
	type args struct {
		domain url.URL
		sub    url.URL
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "Same domain",
			args: args{
				domain: url.URL{Host: "example.com"},
				sub:    url.URL{Host: "example.com"},
			},
			want: true,
		},
		{
			name: "Subdomain is smaller",
			args: args{
				domain: url.URL{Host: "contact.apple.com"},
				sub:    url.URL{Host: "apple.com"},
			},
			want: false,
		},
		{
			name: "Different domain",
			args: args{
				domain: url.URL{Host: "example.com"},
				sub:    url.URL{Host: "example2.com"},
			},
			want: false,
		},
		{
			name: "Different domain, different TLD",
			args: args{
				domain: url.URL{Host: "example.com"},
				sub:    url.URL{Host: "example.net"},
			},
			want: false,
		},
		{
			name: "Same domain, but www",
			args: args{
				domain: url.URL{Host: "www.example.com"},
				sub:    url.URL{Host: "example.com"},
			},
			want: true,
		},
		{
			name: "Same domain, but www",
			args: args{
				domain: url.URL{Host: "example.com"},
				sub:    url.URL{Host: "www.example.com"},
			},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isSubdomainOfDomain(tt.args.domain, tt.args.sub); got != tt.want {
				t.Errorf("isSubdomainOfDomain() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUrlParsing(t *testing.T) {
	type testcase struct {
		name     string
		url      string
		expected url.URL
		err      bool
	}
	testcases := []testcase{
		{
			name:     "Simple valid URL with www",
			url:      "https://www.example.com",
			expected: url.URL{Scheme: "https", Host: "www.example.com"},
			err:      false,
		},
		{
			name:     "Simple valid URL with path",
			url:      "example.com",
			expected: url.URL{Host: "example.com"},
			err:      false,
		},
		{
			name: "Simple valid URL with path and www",
			url:  "https://www.example.com/path",
			expected: url.URL{
				Scheme: "https",
				Host:   "www.example.com",
				Path:   "/path",
			},
			err: false,
		},
		{
			name:     "Valid URL without scheme",
			url:      "www.example.com/path",
			expected: url.URL{Host: "www.example.com", Path: "/path"},
			err:      false,
		},
		{
			url: "https://www.example.com/path?query=1#aboba",
			expected: url.URL{
				Scheme:   "https",
				Host:     "www.example.com",
				Path:     "/path",
				RawQuery: "query=1",
				Fragment: "",
			},
			err: false,
		},
		{
			url:      "htt://www.example.com/path?query=1#aboba",
			expected: url.URL{},
			err:      true,
		},
		{
			url:      "http://https://www.example.com/path?query=1#aboba",
			expected: url.URL{},
			err:      true,
		},
	}
	for _, tc := range testcases {
		t.Run(tc.url, func(t *testing.T) {
			u, err := ParseRawURL(tc.url)
			t.Log(u)
			assert.Equal(t, u.Host, tc.expected.Host)
			assert.Equal(t, u.Scheme, tc.expected.Scheme)
			assert.Equal(t, u.Path, tc.expected.Path)
			assert.Equal(t, u.RawQuery, tc.expected.RawQuery)
			assert.Equal(t, u.Fragment, tc.expected.Fragment)
			assert.Equal(t, err != nil, tc.err)
		})
	}
}

func TestDomainExtraction(t *testing.T) {
	type args struct {
		input string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "Simple domain",
			args: args{
				input: "example.com",
			},
			want: "example.com",
		},
		{
			name: "Domain with www",
			args: args{
				input: "www.example.com",
			},
			want: "example.com",
		},
		{
			name: "Domain with subdomain",
			args: args{
				input: "example.com/path",
			},
			want: "example.com",
		},
		{
			name: "Subdomain",
			args: args{
				input: "https://example.com/path",
			},
			want: "example.com",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsedURL, _ := ParseRawURL(tt.args.input)
			if got := ExtractDomain(*parsedURL); got != tt.want {
				t.Errorf("ExtractDomain() = %v, want %v", got, tt.want)
			}
		})
	}
}
