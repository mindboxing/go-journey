package app_config

import (
	"os"

	"gopkg.in/yaml.v2"
)

type Gateway struct {
	Routes  []Route           `yaml:"routes"`
	Filters map[string]Filter `yaml:"filters"`
}

type Route struct {
	Method string   `yaml:"method"`
	Path   string   `yaml:"path"`
	Url    string   `yaml:"url"`
	Before []string `yaml:"before"`
	After  []string `yaml:"after"`
}

type Filter struct {
	Type      string            `yaml:"type"`
	Parameter map[string]string `yaml:"parameter"`
}

var GwCfg Gateway

func ReadConfig() {
	f, err := os.Open("configs/service/service1.yaml")

	if err != nil {
		panic(err)
	}

	defer f.Close()

	decoder := yaml.NewDecoder(f)
	err = decoder.Decode(&GwCfg)

	if err != nil {
		panic(err)
	}
}
