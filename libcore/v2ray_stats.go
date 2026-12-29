package libcore

import (
	"context"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/option"
	tun "github.com/sagernet/sing-tun"
	"github.com/sagernet/sing/common/bufio"
	E "github.com/sagernet/sing/common/exceptions"
	N "github.com/sagernet/sing/common/network"
)

// sbV2rayServer is a lightweight v2ray-style stats collector used by NekoBox
// for traffic accounting and speed tests. It is the in-tree replacement of the
// former fork-only github.com/sagernet/sing-box/boxapi package.
type sbV2rayServer struct {
	ss *sbStatsService
}

func newSbV2rayServer(options option.V2RayStatsServiceOptions) *sbV2rayServer {
	return &sbV2rayServer{
		ss: newSbStatsService(options),
	}
}

func (s *sbV2rayServer) Start() error                            { return nil }
func (s *sbV2rayServer) Close() error                            { return nil }
func (s *sbV2rayServer) StatsService() adapter.ConnectionTracker { return s.ss }

// QueryStats follows the NekoRay style API.
func (s *sbV2rayServer) QueryStats(name string) int64 {
	value, err := s.ss.GetStats(context.TODO(), name, true)
	if err == nil {
		return value
	}
	return 0
}

type sbStatsService struct {
	createdAt time.Time
	inbounds  map[string]bool
	outbounds map[string]bool
	users     map[string]bool
	access    sync.Mutex
	counters  map[string]*atomic.Int64
}

var _ adapter.ConnectionTracker = (*sbStatsService)(nil)

func newSbStatsService(options option.V2RayStatsServiceOptions) *sbStatsService {
	if !options.Enabled {
		return nil
	}
	inbounds := make(map[string]bool)
	outbounds := make(map[string]bool)
	users := make(map[string]bool)
	for _, inbound := range options.Inbounds {
		inbounds[inbound] = true
	}
	for _, outbound := range options.Outbounds {
		outbounds[outbound] = true
	}
	for _, user := range options.Users {
		users[user] = true
	}
	return &sbStatsService{
		createdAt: time.Now(),
		inbounds:  inbounds,
		outbounds: outbounds,
		users:     users,
		counters:  make(map[string]*atomic.Int64),
	}
}

func (s *sbStatsService) RoutedConnection(ctx context.Context, conn net.Conn, metadata adapter.InboundContext, matchedRule adapter.Rule, matchOutbound adapter.Outbound) net.Conn {
	return s.RoutedConnectionInternal(metadata.Inbound, matchOutbound.Tag(), metadata.User, conn, true)
}

func (s *sbStatsService) RoutedConnectionInternal(inbound string, outbound string, user string, conn net.Conn, directIn bool) net.Conn {
	readCounter, writeCounter := s.countersFor(inbound, outbound, user)
	if readCounter == nil && writeCounter == nil {
		return conn
	}
	if directIn {
		conn = bufio.NewInt64CounterConn(conn, readCounter, writeCounter)
	} else {
		conn = bufio.NewInt64CounterConn(conn, writeCounter, readCounter)
	}
	return conn
}

func (s *sbStatsService) RoutedPacketConnection(ctx context.Context, conn N.PacketConn, metadata adapter.InboundContext, matchedRule adapter.Rule, matchOutbound adapter.Outbound) N.PacketConn {
	readCounter, writeCounter := s.countersFor(metadata.Inbound, matchOutbound.Tag(), metadata.User)
	if readCounter == nil && writeCounter == nil {
		return conn
	}
	return bufio.NewInt64CounterPacketConn(conn, readCounter, nil, writeCounter, nil)
}

// RoutedFlow is required by adapter.ConnectionTracker but not used by the
// per-connection stats collector.
func (s *sbStatsService) RoutedFlow(ctx context.Context, metadata adapter.InboundContext, matchedRule adapter.Rule, matchOutbound adapter.Outbound) tun.FlowTracker {
	return nil
}

func (s *sbStatsService) countersFor(inbound string, outbound string, user string) (readCounter []*atomic.Int64, writeCounter []*atomic.Int64) {
	countInbound := inbound != "" && s.inbounds[inbound]
	countOutbound := outbound != "" && s.outbounds[outbound]
	countUser := user != "" && s.users[user]
	if !countInbound && !countOutbound && !countUser {
		return nil, nil
	}
	s.access.Lock()
	defer s.access.Unlock()
	if countInbound {
		readCounter = append(readCounter, s.loadOrCreateCounter("inbound>>>"+inbound+">>>traffic>>>uplink"))
		writeCounter = append(writeCounter, s.loadOrCreateCounter("inbound>>>"+inbound+">>>traffic>>>downlink"))
	}
	if countOutbound {
		readCounter = append(readCounter, s.loadOrCreateCounter("outbound>>>"+outbound+">>>traffic>>>uplink"))
		writeCounter = append(writeCounter, s.loadOrCreateCounter("outbound>>>"+outbound+">>>traffic>>>downlink"))
	}
	if countUser {
		readCounter = append(readCounter, s.loadOrCreateCounter("user>>>"+user+">>>traffic>>>uplink"))
		writeCounter = append(writeCounter, s.loadOrCreateCounter("user>>>"+user+">>>traffic>>>downlink"))
	}
	return readCounter, writeCounter
}

func (s *sbStatsService) GetStats(ctx context.Context, name string, reset bool) (int64, error) {
	s.access.Lock()
	counter, loaded := s.counters[name]
	s.access.Unlock()
	if !loaded {
		return 0, E.New(name, " not found.")
	}
	if reset {
		return counter.Swap(0), nil
	}
	return counter.Load(), nil
}

//nolint:staticcheck
func (s *sbStatsService) loadOrCreateCounter(name string) *atomic.Int64 {
	counter, loaded := s.counters[name]
	if loaded {
		return counter
	}
	counter = &atomic.Int64{}
	s.counters[name] = counter
	return counter
}
