package action

import (
	"mws/internal/utils"
	"mws/pkg/errors"
	"mws/pkg/profile"
)

type Get struct {
	cfg *Config
}

func NewGet(cfg *Config) *Get { return &Get{cfg: cfg} }

func (a *Get) Run(name string) (*profile.Profile, error) {
	if valid := utils.IsValidName(name); !valid {
		return nil, errors.ErrInvalidName
	}
	return a.cfg.Storage.Get(name)
}
