package client

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// IPFrom resolves the client IP from request headers and the peer address.
func IPFrom(header http.Header, peerAddr string) string {
	// A nil header is treated as absent so callers without an HTTP
	// request (field middleware on a bare context) stay safe.
	if header == nil {
		header = http.Header{}
	}
	if custom := header.Get(clientIPHeader); custom != "" {
		if ip := strings.TrimSpace(custom); ip != "" {
			return ip
		}
	}
	if forwarded := header.Get(forwardedForHeader); forwarded != "" {
		first, _, _ := strings.Cut(forwarded, ",")
		if ip := strings.TrimSpace(first); ip != "" {
			return ip
		}
	}
	if real := header.Get(realIPHeader); real != "" {
		return strings.TrimSpace(real)
	}
	host, _, err := net.SplitHostPort(peerAddr)
	if err == nil {
		return host
	}
	return peerAddr
}

func parseIP(raw string) netip.Addr {
	ip, err := netip.ParseAddr(raw)
	if err != nil {
		return netip.Addr{}
	}
	return ip.Unmap()
}
