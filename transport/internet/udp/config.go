package udp

import (
	"github.com/arsydoni4326-alt/xray-core/common"
	"github.com/arsydoni4326-alt/xray-core/transport/internet"
)

func init() {
	common.Must(internet.RegisterProtocolConfigCreator(protocolName, func() interface{} {
		return new(Config)
	}))
}
