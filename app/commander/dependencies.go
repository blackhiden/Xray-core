package commander

import (
	"github.com/blackhiden/xray-core/app/log"
	"github.com/blackhiden/xray-core/app/observatory"
	"github.com/blackhiden/xray-core/app/outbound"
	"github.com/blackhiden/xray-core/app/proxyman/inbound"
	"github.com/blackhiden/xray-core/app/router"
	"github.com/blackhiden/xray-core/app/stats"
	"github.com/blackhiden/xray-core/core/configpb"
)

// Dependencies supplies the built-in service factories with their instance's components.
type Dependencies struct {
	Logger      *log.Instance
	Observatory observatory.Observatory
	Router      *router.Router
	Stats       *stats.Instance
	Inbound     *inbound.Manager
	Outbound    outbound.Manager
	AddInbound  func(*configpb.InboundHandlerConfig) error
	AddOutbound func(*configpb.OutboundHandlerConfig) error
}
