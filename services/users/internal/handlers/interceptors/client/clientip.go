package client

import (
	"net"
	"net/http"
	"net/netip"
	"strings"

	connectrpc "connectrpc.com/connect"
)

func ClientIP(req connectrpc.AnyRequest) string {
	return IPFrom(req.Header(), req.Peer().Addr)
}

// IPFrom resolves the client IP from request headers and the peer address.
func IPFrom(header http.Header, peerAddr string) string {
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
