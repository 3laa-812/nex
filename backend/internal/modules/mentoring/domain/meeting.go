package domain

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

// ErrMeetingUnavailable means no valid meeting link could be created.
var ErrMeetingUnavailable = errors.New("mentoring: meeting provider unavailable")

// ValidateMeetingURL accepts only public HTTPS meeting links. It rejects other
// schemes, loopback and private network hosts, single-label or numeric hosts,
// and reserved example domains.
func ValidateMeetingURL(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 2048 {
		return errors.New("meeting url: empty or too long")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return errors.New("meeting url: malformed")
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return errors.New("meeting url: only https is allowed")
	}
	if u.User != nil {
		return errors.New("meeting url: credentials are not allowed")
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host == "" {
		return errors.New("meeting url: missing host")
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return errors.New("meeting url: internal host is not allowed")
	}
	if host == "example.com" || strings.HasSuffix(host, ".example.com") ||
		host == "example.org" || strings.HasSuffix(host, ".example.org") ||
		host == "example.net" || strings.HasSuffix(host, ".example.net") ||
		strings.HasSuffix(host, ".example") || strings.HasSuffix(host, ".invalid") {
		return errors.New("meeting url: reserved domain is not allowed")
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() ||
			ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
			return errors.New("meeting url: private address is not allowed")
		}
	} else {
		if !strings.Contains(host, ".") {
			return errors.New("meeting url: single-label host is not allowed")
		}
		if numericHost(host) {
			return errors.New("meeting url: numeric host is not allowed")
		}
	}
	return nil
}

// numericHost catches shorthand and encoded IPv4 forms such as 127.1,
// 2130706433 or 0x7f.0.0.1 that a browser may resolve to loopback.
func numericHost(host string) bool {
	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return false
	}
	for _, label := range labels {
		if label == "" {
			return false
		}
		isNum := true
		for _, r := range label {
			if (r < '0' || r > '9') && (r < 'a' || r > 'f') && r != 'x' {
				isNum = false
				break
			}
		}
		if !isNum {
			return false
		}
	}
	return true
}
