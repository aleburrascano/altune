package egress

import (
	"altune/api/platform/outbound/internal/core"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

const liveMaxConnsPerHost = 8

var ErrNonPublicAddr = core.ErrNonPublicAddr

func refuseNonPublicDial(_, address string, _ syscall.RawConn) error {
	addrPort, err := netip.ParseAddrPort(address)
	if err != nil || !core.PublicAddr(addrPort.Addr()) {
		return ErrNonPublicAddr
	}
	return nil
}

func NewGuardedTransport() http.RoundTripper { return baseTransport() }

func baseTransport() http.RoundTripper {
	t, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return http.DefaultTransport
	}
	c := t.Clone()
	c.MaxConnsPerHost = liveMaxConnsPerHost
	c.DialContext = providerDialer().DialContext
	return c
}

const (
	providerDialTimeout   = 30 * time.Second
	providerDialKeepAlive = 30 * time.Second
)

func providerDialer() *net.Dialer {
	return &net.Dialer{
		Timeout:   providerDialTimeout,
		KeepAlive: providerDialKeepAlive,
		Control:   refuseNonPublicDial,
	}
}
