package conf

import (
	"github.com/blackhiden/xray-core/app/version"
	coreversion "github.com/blackhiden/xray-core/common/version"
)

type VersionConfig struct {
	MinVersion string `json:"min"`
	MaxVersion string `json:"max"`
}

func (c *VersionConfig) Build() (*version.Config, error) {
	return &version.Config{
		CoreVersion: coreversion.String(),
		MinVersion:  c.MinVersion,
		MaxVersion:  c.MaxVersion,
	}, nil
}
