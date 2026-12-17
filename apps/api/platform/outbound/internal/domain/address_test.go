package domain_test

import (
	"altune/api/platform/outbound/internal/domain"
	"net/netip"
	"testing"

	"pgregory.net/rapid"
)

func TestPublicAddr_RefusesEveryNonPublicRange(t *testing.T) {
	for _, addr := range []string{
		"10.0.0.1", "172.16.0.1", "192.168.1.1", "127.0.0.1", "169.254.169.254", "0.1.2.3",
		"100.64.0.1", "192.0.0.8", "198.18.0.1", "240.0.0.1", "255.255.255.255", "224.0.0.1",
		"::1", "::", "fe80::1%eth0", "fc00::1", "::ffff:10.0.0.1", "::a00:1",
		"64:ff9b::a00:1", "64:ff9b:1::1", "2002::1",
	} {
		if domain.PublicAddr(netip.MustParseAddr(addr)) {
			t.Errorf("%s is treated as public, want it refused", addr)
		}
	}
}

func TestPublicAddr_AllowsPublicAddresses(t *testing.T) {
	for _, addr := range []string{"192.0.2.1", "198.51.100.1", "203.0.113.1", "8.8.8.8", "2001:db8::1", "2606:4700::1111", "::ffff:192.0.2.1"} {
		if !domain.PublicAddr(netip.MustParseAddr(addr)) {
			t.Errorf("%s is refused, want it treated as public", addr)
		}
	}
}

func TestPublicAddr_RefusesEveryAddressInsideAPrivateOrSharedRange(t *testing.T) {
	ranges := []netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/8"),
		netip.MustParsePrefix("172.16.0.0/12"),
		netip.MustParsePrefix("192.168.0.0/16"),
		netip.MustParsePrefix("100.64.0.0/10"),
		netip.MustParsePrefix("127.0.0.0/8"),
		netip.MustParsePrefix("169.254.0.0/16"),
	}
	rapid.Check(t, func(r *rapid.T) {
		prefix := rapid.SampledFrom(ranges).Draw(r, "range")
		base := prefix.Addr().As4()
		host := rapid.Uint32Range(0, 1<<(32-prefix.Bits())-1).Draw(r, "host")
		addr := netip.AddrFrom4([4]byte{base[0] | byte(host>>24), base[1] | byte(host>>16), base[2] | byte(host>>8), base[3] | byte(host)})
		mapped := netip.AddrFrom16(addr.As16())

		if domain.PublicAddr(addr) || domain.PublicAddr(mapped) {
			r.Fatalf("%s (or its IPv4-mapped form) in %s is treated as public", addr, prefix)
		}
	})
}
