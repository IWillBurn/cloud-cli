package action

import (
	"mws/internal/utils"
	"mws/pkg/errors"
)

type Delete struct {
	cfg *Config
}

func NewDelete(cfg *Config) *Delete { return &Delete{cfg: cfg} }

func (a *Delete) Run(name string) error {
	if valid := utils.IsValidName(name); !valid {
		return errors.ErrInvalidName
	}
	return a.cfg.Storage.Delete(name)
}
