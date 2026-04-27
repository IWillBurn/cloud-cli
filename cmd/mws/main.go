package main

import (
	"os"

	"mws/pkg/action"
	"mws/pkg/cmd"
	"mws/pkg/driver/yaml"
	"mws/pkg/storage"
)

const path = "./"

func main() {
	cfg := &action.Config{
		Storage: storage.Init(yaml.NewDriver(path)),
	}

	if err := cmd.NewRootCmd(cfg).Execute(); err != nil {
		os.Exit(1)
	}
}
