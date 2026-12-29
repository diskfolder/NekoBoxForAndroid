package libcore

import (
	"context"
	"io"
	"net"
	"sync"

	"github.com/sagernet/sing-box/adapter"
	tun "github.com/sagernet/sing-tun"
	N "github.com/sagernet/sing/common/network"
)

// connectionCloser tracks every routed connection so that
// ResetAllConnections can close them when the network changes.
type connectionCloser struct {
	access sync.Mutex
	conns  map[io.Closer]struct{}
}

var activeConnections = &connectionCloser{
	conns: make(map[io.Closer]struct{}),
}

func (c *connectionCloser) add(conn io.Closer) {
	c.access.Lock()
	c.conns[conn] = struct{}{}
	c.access.Unlock()
}

func (c *connectionCloser) remove(conn io.Closer) {
	c.access.Lock()
	delete(c.conns, conn)
	c.access.Unlock()
}

func (c *connectionCloser) closeAll() {
	c.access.Lock()
	conns := c.conns
	c.conns = make(map[io.Closer]struct{})
	c.access.Unlock()
	for conn := range conns {
		_ = conn.Close()
	}
}

var _ adapter.ConnectionTracker = (*connectionCloser)(nil)

func (c *connectionCloser) RoutedConnection(ctx context.Context, conn net.Conn, metadata adapter.InboundContext, matchedRule adapter.Rule, matchOutbound adapter.Outbound) net.Conn {
	tracked := &trackedConn{Conn: conn, closer: c}
	c.add(tracked)
	return tracked
}

func (c *connectionCloser) RoutedPacketConnection(ctx context.Context, conn N.PacketConn, metadata adapter.InboundContext, matchedRule adapter.Rule, matchOutbound adapter.Outbound) N.PacketConn {
	tracked := &trackedPacketConn{PacketConn: conn, closer: c}
	c.add(tracked)
	return tracked
}

func (c *connectionCloser) RoutedFlow(ctx context.Context, metadata adapter.InboundContext, matchedRule adapter.Rule, matchOutbound adapter.Outbound) tun.FlowTracker {
	return nil
}

type trackedConn struct {
	net.Conn
	closer *connectionCloser
}

func (c *trackedConn) Close() error {
	c.closer.remove(c)
	return c.Conn.Close()
}

func (c *trackedConn) Upstream() any {
	return c.Conn
}

type trackedPacketConn struct {
	N.PacketConn
	closer *connectionCloser
}

func (c *trackedPacketConn) Close() error {
	c.closer.remove(c)
	return c.PacketConn.Close()
}

func (c *trackedPacketConn) Upstream() any {
	return c.PacketConn
}
