package libcore

import (
	"context"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/adapter"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/dns"
	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
)

// newBoxContext builds the box context with the standard sing-box registries.
// The only customization is the "local" DNS transport, which is backed by
// Android's resolver when a platform transport is provided.
func newBoxContext(ctx context.Context, localTransport LocalDNSTransport) context.Context {
	dnsRegistry := include.DNSTransportRegistry()
	if localTransport != nil {
		dns.RegisterTransport[option.LocalDNSServerOptions](dnsRegistry, C.DNSTypeLocal,
			func(ctx context.Context, logger log.ContextLogger, tag string, options option.LocalDNSServerOptions) (adapter.DNSTransport, error) {
				return newPlatformTransport(localTransport, tag, options), nil
			})
	}
	return box.Context(ctx,
		include.InboundRegistry(),
		include.OutboundRegistry(),
		include.EndpointRegistry(),
		dnsRegistry,
		include.ServiceRegistry(),
		include.CertificateProviderRegistry(),
	)
}
