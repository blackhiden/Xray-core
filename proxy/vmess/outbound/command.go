package outbound

import (
	"github.com/arsydoni4326-alt/xray-core/common/net"
	"github.com/arsydoni4326-alt/xray-core/common/protocol"
)

// As a stub command consumer.
func (h *Handler) handleCommand(dest net.Destination, cmd protocol.ResponseCommand) {
	switch cmd.(type) {
	default:
	}
}
