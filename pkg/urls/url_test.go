package urls

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsUseful(t *testing.T) {
	t.Parallel()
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
					ResolvedURL: "https://www.apple.com/us/search",
					Type:        "href",
					TagName:     "a",
					AnchorText:  &anchor,
				},
				hostURL: url.URL{Host: "www.apple.com", Scheme: "https"},
			},
			want: true,
		},
		{
			name: "URL is not useful, no type",
			args: args{
				cu: ScrapedURL{
					ResolvedURL: "https://www.apple.com/us/search",
					Type:        "",
				},
				hostURL: url.URL{Host: "www.apple.com", Scheme: "https"},
			},
		},
		{
			"URL is useful and different only by www and scheme",
			args{
				cu: ScrapedURL{
					ResolvedURL: "https://www.apple.com/us/search",
					Type:        "href",
					TagName:     "a",
					AnchorText:  &anchor,
				},
				hostURL: url.URL{Host: "apple.com", Scheme: "http"},
			},
			true,
		},
		{
			"URL is not useful, not subdomain",
			args{
				cu: ScrapedURL{
					ResolvedURL: "https://www.apple.com/us/search",
					Type:        "href",
				},
				hostURL: url.URL{Host: "www.google.com", Scheme: "https"},
			},
			false,
		},
		{
			"URL is not useful, same domain, but not subdomain",
			args{
				cu: ScrapedURL{
					ResolvedURL: "https://www.apple.com/us/search",
					Type:        "href",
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
	t.Parallel()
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

func TestJoinURLs(t *testing.T) {
	type args struct {
		baseURL string
		relURL  string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "Base test",
			args: args{
				baseURL: "https://www.apple.com",
				relURL:  "/contact",
			},
			want: "https://www.apple.com/contact",
		},
		{
			name: "Base test, with query",
			args: args{
				baseURL: "https://www.apple.com?q=1",
				relURL:  "/contact",
			},
			want: "https://www.apple.com/contact",
		},
		{
			name: "Two absolute URLs",
			args: args{
				baseURL: "https://www.apple.com/us/search",
				relURL:  "https://www.apple.com/us/shop",
			},
			want: "https://www.apple.com/us/shop",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := JoinURLs(tt.args.baseURL, tt.args.relURL)
			if (err != nil) != tt.wantErr {
				t.Errorf("JoinURLs() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("JoinURLs() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStringify(t *testing.T) {
	tt := []struct {
		name string
		u    *url.URL
	}{
		{
			name: "Simple",
			u: &url.URL{
				Host:   "apple.com",
				Scheme: "http",
				Path:   "/",
			},
		},
	}

	for _, c := range tt {
		t.Run(c.name, func(ttt *testing.T) {
			t.Log(c.u.String())
		})
	}
}

func TestURLOptions(t *testing.T) {
	tt := []struct {
		name     string
		u        *url.URL
		expected []url.URL
		err      error
	}{
		{
			name: "Only domain",
			u: &url.URL{
				Host: "apple.com",
				Path: "/",
			},
			expected: []url.URL{
				{
					Host:   "apple.com",
					Scheme: "https",
					Path:   "/",
				},
				{
					Host:   "www.apple.com",
					Scheme: "https",
					Path:   "/",
				},
				{
					Host:   "apple.com",
					Scheme: "http",
					Path:   "/",
				},
				{
					Host:   "www.apple.com",
					Scheme: "http",
					Path:   "/",
				},
			},
			err: nil,
		},
		{
			name: "Domain with http",
			u: &url.URL{
				Host:   "apple.com",
				Scheme: "http",
				Path:   "/",
			},
			expected: []url.URL{
				{
					Host:   "apple.com",
					Scheme: "http",
					Path:   "/",
				},
				{
					Host:   "www.apple.com",
					Scheme: "http",
					Path:   "/",
				},
			},
			err: nil,
		},
		{
			name: "Domain with https",
			u: &url.URL{
				Host:   "apple.com",
				Scheme: "https",
				Path:   "/",
			},
			expected: []url.URL{
				{
					Host:   "apple.com",
					Scheme: "https",
					Path:   "/",
				},
				{
					Host:   "www.apple.com",
					Scheme: "https",
					Path:   "/",
				},
			},
			err: nil,
		},
		{
			name: "Domain with www",
			u: &url.URL{
				Host: "www.apple.com",
				Path: "/",
			},
			expected: []url.URL{
				{
					Host:   "www.apple.com",
					Scheme: "https",
					Path:   "/",
				},
				{
					Host:   "www.apple.com",
					Scheme: "http",
					Path:   "/",
				},
			},
			err: nil,
		},
		{
			name: "All",
			u: &url.URL{
				Host:   "www.apple.com",
				Scheme: "http",
				Path:   "/",
			},
			expected: []url.URL{
				{
					Host:   "www.apple.com",
					Scheme: "http",
					Path:   "/",
				},
			},
			err: nil,
		},
	}
	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			got, err := GetURLOptions(tc.u)
			assert.Equal(t, tc.err, err)
			assert.Equal(t, tc.expected, got)
		})
	}
}
