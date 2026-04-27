package yaml

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	customerrors "mws/pkg/errors"
	"mws/pkg/profile"
)

const fileExt = ".yaml"

type YAML struct {
	dir string
}

func NewDriver(dir string) *YAML { return &YAML{dir: dir} }

func (d *YAML) path(name string) string {
	return filepath.Join(d.dir, name+fileExt)
}

func (d *YAML) ensureDir() error {
	return os.MkdirAll(d.dir, 0o755)
}

func (d *YAML) Create(p *profile.Profile) error {
	if err := d.ensureDir(); err != nil {
		return fmt.Errorf("ensure directory: %w", err)
	}
	if _, err := os.Stat(d.path(p.Name)); err == nil {
		return fmt.Errorf("%w: %s", customerrors.ErrAlreadyExists, p.Name)
	}
	data, err := yaml.Marshal(p)
	if err != nil {
		return fmt.Errorf("marshal profile: %w", err)
	}
	return os.WriteFile(d.path(p.Name), data, 0o644)
}

func (d *YAML) Get(name string) (*profile.Profile, error) {
	data, err := os.ReadFile(d.path(name))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s", customerrors.ErrNotFound, name)
		}
		return nil, err
	}
	p := &profile.Profile{Name: name}
	if err := yaml.Unmarshal(data, p); err != nil {
		return nil, fmt.Errorf("unmarshal profile: %w", err)
	}
	return p, nil
}

func (d *YAML) List() ([]*profile.Profile, error) {
	entries, err := os.ReadDir(d.dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []*profile.Profile{}, nil
		}
		return nil, err
	}
	out := make([]*profile.Profile, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != fileExt {
			continue
		}
		name := strings.TrimSuffix(e.Name(), fileExt)
		p, err := d.Get(name)
		if err != nil {
			continue
		}
		out = append(out, p)
	}
	return out, nil
}

func (d *YAML) Delete(name string) error {
	err := os.Remove(d.path(name))
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: %s", customerrors.ErrNotFound, name)
	}
	return err
}
