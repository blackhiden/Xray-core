//go:build openbsd

package buf

import (
	"io"
	"syscall"

	"github.com/blackhiden/xray-core/app/stats"
)

func useReadV() bool {
	return false
}

func NewReadVReader(reader io.Reader, rawConn syscall.RawConn, counter stats.Counter) Reader {
	panic("not implemented")
}
