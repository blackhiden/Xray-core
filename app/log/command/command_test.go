package command_test

import (
	"context"
	"testing"

	"github.com/blackhiden/xray-core/app/dispatcher"
	"github.com/blackhiden/xray-core/app/log"
	. "github.com/blackhiden/xray-core/app/log/command"
	"github.com/blackhiden/xray-core/app/proxyman"
	_ "github.com/blackhiden/xray-core/app/proxyman/inbound"
	_ "github.com/blackhiden/xray-core/app/proxyman/outbound"
	"github.com/blackhiden/xray-core/common"
	"github.com/blackhiden/xray-core/common/serial"
	"github.com/blackhiden/xray-core/core"
)

func TestLoggerRestart(t *testing.T) {
	v, err := core.New(&core.Config{
		App: []*serial.TypedMessage{
			serial.ToTypedMessage(&log.Config{}),
			serial.ToTypedMessage(&dispatcher.Config{}),
			serial.ToTypedMessage(&proxyman.InboundConfig{}),
			serial.ToTypedMessage(&proxyman.OutboundConfig{}),
		},
	})
	common.Must(err)
	common.Must(v.Start())

	server := &LoggerServer{
		V: v,
	}
	common.Must2(server.RestartLogger(context.Background(), &RestartLoggerRequest{}))
}
