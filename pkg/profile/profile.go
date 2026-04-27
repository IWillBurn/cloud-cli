package profile

type Profile struct {
	Name    string `yaml:"-"`
	User    string `yaml:"user"`
	Project string `yaml:"project"`
}
