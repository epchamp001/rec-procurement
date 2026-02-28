package main

import (
	"fmt"
	"os"

	"github.com/spf13/pflag"
)

func setupFlag() (cfgPath string, envPath string) {
	pflag.StringVar(&cfgPath, "config", "", "path to config.yaml")
	pflag.StringVar(&envPath, "env", "", "path to .env file")
	pflag.Parse()

	if cfgPath == "" {
		fmt.Fprintf(os.Stderr, "No config specified\n")
	}
	if envPath == "" {
		envPath = ".env"
	}
	return
}
