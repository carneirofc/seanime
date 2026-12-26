package security

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Outbound request filtering.
//
// Outbound targets here are user-content image/stream/marketplace URLs and whatever
// an extension decides to fetch. They are supposed to be public, so refusing to
// reach private, loopback, link-local and carrier-grade-NAT destinations costs
// nothing legitimate — and inside a cluster those destinations are the API server,
// the kubelet, the cloud metadata endpoint, and every unauthenticated neighbour.
//
// Enforcement happens at DIAL time, on the address actually being connected to.
// Validating the URL string up front cannot work on its own: between the check and
// the connection the name resolves a second time, so a hostname with a short TTL can
// answer publicly for the check and privately for the connection. Dial-time
// filtering also covers redirects for free, since every hop dials again.

// BlocksPrivateEgress reports whether outbound requests are confined to publicly
// routable destinations.
//
// A plain local install is often pointed at a NAS or a LAN source on purpose, so the
// confinement would break legitimate use there. Every server posture — hardened and
// strict, which is what OIDC forces — is confined, because in that posture the
// private addresses within reach are infrastructure, not media.
func BlocksPrivateEgress() bool {
	return IsHardened()
}

// ValidateOutboundUrl is a cheap pre-check that rejects obviously-internal targets
// before a connection is attempted, so callers get a clear error instead of a dial
// failure. It is NOT the enforcement point — HardenedTransport is. Because it can be
// defeated by a rebinding DNS answer, it must never be the only line of defence.
func ValidateOutboundUrl(rawURL string) error {
	if !BlocksPrivateEgress() {
		return nil
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return err
	}

	host := strings.TrimSpace(parsed.Hostname())
	if host == "" {
		return fmt.Errorf("missing host")
	}

	if strings.EqualFold(host, "localhost") {
		return fmt.Errorf("private network access denied: host '%s' resolves to localhost", host)
	}

	if addr, err := netip.ParseAddr(host); err == nil {
		if isPrivateNetworkAddr(addr) {
			return fmt.Errorf("private network access denied: host '%s' is not publicly routable", host)
		}
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	addrs, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		// Fail closed. A name that will not resolve now is not a name worth
		// connecting to, and treating resolution failure as permission turns any
		// transient DNS error into a bypass.
		return fmt.Errorf("could not resolve host '%s': %w", host, err)
	}

	if len(addrs) == 0 {
		return fmt.Errorf("could not resolve host '%s'", host)
	}

	for _, addr := range addrs {
		if isPrivateNetworkAddr(addr) {
			return fmt.Errorf("private network access denied: host '%s' resolves to a private address", host)
		}
	}

	return nil
}

var specialPurposePrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("100::/64"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("fc00::/7"),
	netip.MustParsePrefix("fec0::/10"),
}

var (
	nat64Prefix  = netip.MustParsePrefix("64:ff9b::/96")
	sixToFourNet = netip.MustParsePrefix("2002::/16")
)

func embeddedIPv4(addr netip.Addr) (netip.Addr, bool) {
	bytes := addr.As16()
	switch {
	case nat64Prefix.Contains(addr):
		return netip.AddrFrom4([4]byte(bytes[12:16])), true
	case sixToFourNet.Contains(addr):
		return netip.AddrFrom4([4]byte(bytes[2:6])), true
	default:
		return netip.Addr{}, false
	}
}

func isPrivateNetworkAddr(addr netip.Addr) bool {
	addr = addr.Unmap().WithZone("")

	if !addr.IsValid() {
		return true
	}
	if ipv4, ok := embeddedIPv4(addr); ok {
		return isPrivateNetworkAddr(ipv4)
	}

	return addr.IsLoopback() ||
		addr.IsPrivate() ||
		addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() ||
		addr.IsMulticast() ||
		addr.IsUnspecified() ||
		addr.IsInterfaceLocalMulticast() ||
		slices.ContainsFunc(specialPurposePrefixes, func(prefix netip.Prefix) bool { return prefix.Contains(addr) })
}

func BlocksOutboundAddr(addr netip.Addr) bool {
	return BlocksPrivateEgress() && isPrivateNetworkAddr(addr)
}

// ErrBlockedOutboundAddress is returned by the hardened dialer when a connection
// resolves to a non-public address.
type ErrBlockedOutboundAddress struct {
	Address string
}

func (e *ErrBlockedOutboundAddress) Error() string {
	return fmt.Sprintf("outbound connection to '%s' denied: not a publicly routable address", e.Address)
}

// hardenedDialControl is the last word on where an outbound connection may go. The
// Go runtime calls it with the concrete address it is about to connect to, after
// resolution, on every dial — including each redirect hop and each connection a
// pooled transport opens.
func hardenedDialControl(network string, address string, _ syscall.RawConn) error {
	if !BlocksPrivateEgress() {
		return nil
	}

	host, _, err := net.SplitHostPort(address)
	if err != nil {
		host = address
	}

	addr, err := netip.ParseAddr(host)
	if err != nil {
		// The dialer hands us a literal address; anything else means we cannot tell
		// where this connection is going, so we do not allow it.
		return &ErrBlockedOutboundAddress{Address: address}
	}

	if isPrivateNetworkAddr(addr) {
		return &ErrBlockedOutboundAddress{Address: addr.String()}
	}

	return nil
}

// HardenedDialContext returns a DialContext that enforces the egress policy. Use it
// when a caller needs its own transport (custom TLS or HTTP/2 settings) but must
// still be confined — attaching this is what makes that transport safe.
func HardenedDialContext(timeout time.Duration, keepAlive time.Duration) func(ctx context.Context, network string, addr string) (net.Conn, error) {
	dialer := &net.Dialer{
		Timeout:   timeout,
		KeepAlive: keepAlive,
		Control:   hardenedDialControl,
	}

	return dialer.DialContext
}

func HardenedListenPacket(network string, address string) (net.PacketConn, error) {
	conn, err := net.ListenPacket(network, address)
	if err != nil {
		return nil, err
	}
	return hardenedPacketConn{conn}, nil
}

type hardenedPacketConn struct {
	net.PacketConn
}

func (c hardenedPacketConn) WriteTo(p []byte, target net.Addr) (int, error) {
	if err := hardenedDialControl(target.Network(), target.String(), nil); err != nil {
		return 0, err
	}
	return c.PacketConn.WriteTo(p, target)
}

var (
	hardenedTransportOnce sync.Once
	hardenedTransport     *http.Transport
)

// HardenedTransport returns a shared http.Transport that refuses to connect to
// anything that is not publicly routable. Use it for every outbound request built
// from user, extension or remote-content input.
func HardenedTransport() *http.Transport {
	hardenedTransportOnce.Do(func() {
		dialer := &net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
			Control:   hardenedDialControl,
		}

		hardenedTransport = &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           dialer.DialContext,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          100,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
		}
	})

	return hardenedTransport
}

// HardenedClient returns an http.Client using HardenedTransport.
func HardenedClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Transport: HardenedTransport(),
		Timeout:   timeout,
	}
}
