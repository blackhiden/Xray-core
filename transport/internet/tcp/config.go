package tcp

import (
	"github.com/blackhiden/xray-core/common"
	"github.com/blackhiden/xray-core/transport/internet"
)

func init() {
	common.Must(internet.RegisterProtocolConfigCreator(protocolName, func() interface{} {
		return new(Config)
	}))
}
