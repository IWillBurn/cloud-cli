package action

import "mws/pkg/profile"

type List struct {
	cfg *Config
}

func NewList(cfg *Config) *List { return &List{cfg: cfg} }

func (a *List) Run() ([]*profile.Profile, error) {
	return a.cfg.Storage.List()
}
