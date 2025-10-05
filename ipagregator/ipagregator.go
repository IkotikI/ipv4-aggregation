package ipagregator

import "net/netip"

type Aggregator interface {
	Insert(ip netip.Addr)
	Lookup(ip netip.Addr) bool
	GetPrefixes() []netip.Prefix
}
