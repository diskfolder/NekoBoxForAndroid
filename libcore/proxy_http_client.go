package libcore

import (
	"context"
	"net"
	"net/http"
	"time"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/common/dialer"
	"github.com/sagernet/sing/common/metadata"
)

// createProxyHTTPClient builds an HTTP client that dials through the default
// outbound of the given box instance. When box is nil, direct dialing is used.
func createProxyHTTPClient(box *box.Box, tracker adapter.ConnectionTracker) *http.Client {
	transport := &http.Transport{
		TLSHandshakeTimeout:   time.Second * 3,
		ResponseHeaderTimeout: time.Second * 3,
	}

	if box != nil {
		transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			return dialThroughBox(ctx, box, tracker, network, addr)
		}
	}

	return &http.Client{Transport: transport}
}

func dialThroughBox(ctx context.Context, box *box.Box, tracker adapter.ConnectionTracker, network, addr string) (net.Conn, error) {
	defaultOutboundTag := box.Outbound().Default().Tag()
	conn, err := dialer.NewDetour(box.Outbound(), defaultOutboundTag, true).DialContext(ctx, network, metadata.ParseSocksaddr(addr))
	if err != nil {
		return nil, err
	}
	if statsService, ok := tracker.(*sbStatsService); ok {
		conn = statsService.RoutedConnectionInternal("", defaultOutboundTag, "", conn, false)
	}
	return conn, nil
}
