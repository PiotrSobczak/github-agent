package nettool

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

type LookupIPAddr func(ctx context.Context, host string) ([]net.IPAddr, error)

// MultiURL is an immutable URL that has scheme, port, and one or more IP addresses.
type MultiURL struct {
	// All fields are comparable so that the type is comparable itself.

	scheme    string
	addresses string // Should have been []netip.Addr, but it's a string to make the type comparable.
	port      uint16
}

func NewMultiURL(scheme string, port uint16, addresses ...netip.Addr) MultiURL {
	if scheme == "" {
		panic("multi URL: empty scheme. This is a programming error. Please open an issue in https://gitlab.com/gitlab-org/cluster-integration/gitlab-agent/-/issues")
	}
	if len(addresses) == 0 {
		panic("multi URL: no addresses and no host. This is a programming error. Please open an issue in https://gitlab.com/gitlab-org/cluster-integration/gitlab-agent/-/issues")
	}
	return MultiURL{
		scheme:    scheme,
		addresses: joinAddresses(addresses...),
		port:      port,
	}
}

func (u MultiURL) String() string {
	var sb strings.Builder
	sb.WriteString(u.scheme)
	sb.WriteByte(':')
	for i, addr := range u.Addresses() {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(addr.String())
	}
	sb.WriteByte('|')
	sb.WriteString(strconv.FormatUint(uint64(u.port), 10))
	return sb.String()
}

func (u MultiURL) Scheme() string {
	return u.scheme
}

func (u MultiURL) Addresses() []netip.Addr {
	return splitAddresses(u.addresses)
}

func (u MultiURL) Port() uint16 {
	return u.port
}

// ParseMultiURL parses addr according to the following opaque URL schema:
// scheme:ip[,ip]|port
func ParseMultiURL(addr string) (MultiURL, error) {
	scheme, rest, found := strings.Cut(addr, ":")
	if !found || scheme == "" {
		return MultiURL{}, fmt.Errorf("scheme not found in: %s", addr)
	}
	ipsStr, portStr, found := strings.Cut(rest, "|")
	if !found {
		return MultiURL{}, fmt.Errorf("port not found in: %s", addr)
	}
	port, err := strconv.ParseUint(portStr, 10, 16)
	if err != nil {
		return MultiURL{}, fmt.Errorf("port in %s: %w", addr, err)
	}
	ipsList := strings.Split(ipsStr, ",")
	if len(ipsList) == 0 {
		return MultiURL{}, fmt.Errorf("no IPs in: %s", addr)
	}
	addresses := make([]netip.Addr, 0, len(ipsList))
	for _, ipStr := range ipsList {
		ip, err := netip.ParseAddr(ipStr)
		if err != nil {
			return MultiURL{}, fmt.Errorf("IP parsing in %s: %w", addr, err)
		}
		addresses = append(addresses, ip)
	}
	return MultiURL{
		scheme:    scheme,
		addresses: joinAddresses(addresses...),
		port:      uint16(port),
	}, nil
}

// ParseURL turns a URL into a MultiURL.
// See MultiURLFromURL.
func ParseURL(ctx context.Context, addr string, resolve LookupIPAddr) (MultiURL, error) {
	u, err := url.Parse(addr)
	if err != nil {
		return MultiURL{}, err
	}
	return MultiURLFromURL(ctx, u, resolve)
}

// MultiURLFromURL turns a URL into a MultiURL.
// The provided URL must:
// - not be an opaque.
// - have a scheme.
// - host must be an IP address or a domain to be resolved.
// - have a port.
// Context is used for DNS resolution when resolve is provided and the host is not an IP address.
func MultiURLFromURL(ctx context.Context, u *url.URL, resolve LookupIPAddr) (MultiURL, error) {
	if u.Scheme == "" {
		return MultiURL{}, fmt.Errorf("no scheme in: %s", u)
	}
	addrPort, err := netip.ParseAddrPort(u.Host)
	if err == nil {
		return MultiURL{
			scheme:    u.Scheme,
			addresses: joinAddresses(addrPort.Addr()),
			port:      addrPort.Port(),
		}, nil
	}
	if resolve == nil {
		return MultiURL{}, err
	}
	// Host is not an IP address, try to resolve it.
	host, port, err := net.SplitHostPort(u.Host)
	if err != nil {
		return MultiURL{}, err
	}
	portNum, err := strconv.ParseUint(port, 10, 16)
	if err != nil {
		return MultiURL{}, fmt.Errorf("port in %s: %w", u.Host, err)
	}
	addrs, err := resolve(ctx, host)
	if err != nil {
		return MultiURL{}, err
	}
	var addresses []netip.Addr //nolint:prealloc
	for _, addr := range addrs {
		ip, valid := IP2Addr(addr.IP)
		if !valid {
			continue // WAT
		}
		addresses = append(addresses, ip)
	}
	if len(addresses) == 0 {
		return MultiURL{}, fmt.Errorf("no valid IP addresses found for host: %s", host)
	}
	return MultiURL{
		scheme:    u.Scheme,
		addresses: joinAddresses(addresses...),
		port:      uint16(portNum),
	}, nil
}

func joinAddresses(addresses ...netip.Addr) string {
	// We could use a slice, but then we'd have to do a string() cast, which would allocate the second time.
	// Instead, we are using the builder that would do an unsafe (but safe) conversion internally that doesn't allocate.
	var x strings.Builder
	x.Grow(len(addresses) * net.IPv6len)
	for _, addr := range addresses {
		ip16 := addr.As16()
		x.Write(ip16[:])
	}
	return x.String()
}

func splitAddresses(addresses string) []netip.Addr {
	l := len(addresses) / net.IPv6len
	res := make([]netip.Addr, 0, l)

	for n := range l {
		addr := [16]byte([]byte(addresses[n*net.IPv6len : (n+1)*net.IPv6len]))
		res = append(res, netip.AddrFrom16(addr).Unmap())
	}

	return res
}
