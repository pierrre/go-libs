// Package httpurl provides a function to get the full URL of an HTTP request.
package httpurl

import (
	"net/http"
	"net/url"
)

// Get returns the full URL of the [http.Request].
//
// It returns a copy of [http.Request].URL with the empty Scheme and Host fields filled in.
// The scheme is "https" if [http.Request].TLS is not nil or the X-Forwarded-Proto header is "https", otherwise "http".
// The host is taken from [http.Request].Host.
func Get(req *http.Request) *url.URL {
	u := copyURL(req.URL)
	scheme(req, u)
	host(req, u)
	return u
}

func copyURL(u *url.URL) *url.URL {
	tmp := *u
	return &tmp
}

func scheme(req *http.Request, u *url.URL) {
	if u.Scheme != "" {
		return
	}
	if req.TLS != nil {
		u.Scheme = "https"
		return
	}
	if req.Header.Get("X-Forwarded-Proto") == "https" {
		u.Scheme = "https"
		return
	}
	u.Scheme = "http"
}

func host(req *http.Request, u *url.URL) {
	if u.Host != "" {
		return
	}
	u.Host = req.Host
}
