package storage

import (
	"mws/pkg/profile"
)

type Driver interface {
	Create(p *profile.Profile) error
	Get(name string) (*profile.Profile, error)
	List() ([]*profile.Profile, error)
	Delete(name string) error
}

type Storage struct {
	Driver Driver
}

func Init(d Driver) *Storage { return &Storage{Driver: d} }

func (s *Storage) Create(p *profile.Profile) error           { return s.Driver.Create(p) }
func (s *Storage) Get(name string) (*profile.Profile, error) { return s.Driver.Get(name) }
func (s *Storage) List() ([]*profile.Profile, error)         { return s.Driver.List() }
func (s *Storage) Delete(name string) error                  { return s.Driver.Delete(name) }
