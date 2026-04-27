package action

import (
	"mws/internal/utils"
	"mws/pkg/errors"
	"mws/pkg/profile"
)

type Create struct {
	cfg *Config

	Name    string
	User    string
	Project string
}

func NewCreate(cfg *Config) *Create { return &Create{cfg: cfg} }

func (a *Create) Run() (*profile.Profile, error) {
	if valid := utils.IsValidName(a.Name); !valid {
		return nil, errors.ErrInvalidName
	}
	p := &profile.Profile{Name: a.Name, User: a.User, Project: a.Project}
	if err := a.cfg.Storage.Create(p); err != nil {
		return nil, err
	}
	return p, nil
}
