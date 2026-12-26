package torrentutil

import (
	"net"
	"net/netip"
	"seanime/internal/security"
	"time"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/iplist"
)

const outboundDialTimeout = 30 * time.Second

type privateAddressBlocklist struct{}

func (privateAddressBlocklist) Lookup(ip net.IP) (iplist.Range, bool) {
	addr, ok := netip.AddrFromSlice(ip)
	return iplist.Range{First: ip, Last: ip, Description: "not publicly routable"}, !ok || security.BlocksOutboundAddr(addr)
}

func (privateAddressBlocklist) NumRanges() int {
	return 1
}

func ApplyEgressPolicy(cfg *torrent.ClientConfig) {
	dial := security.HardenedDialContext(outboundDialTimeout, outboundDialTimeout)
	cfg.HTTPDialContext = dial
	cfg.TrackerDialContext = dial
	cfg.TrackerListenPacket = security.HardenedListenPacket
	cfg.IPBlocklist = privateAddressBlocklist{}
}

func SpecFromMagnet(uri string) (*torrent.TorrentSpec, error) {
	spec, err := torrent.TorrentSpecFromMagnetUri(uri)
	if err != nil {
		return nil, err
	}
	if security.BlocksPrivateEgress() {
		spec.PeerAddrs = nil
	}
	return spec, nil
}
