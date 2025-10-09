package config

import (
	"log"
	"strings"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

// loading configurations based on below order:
// 1- load default
// 2- load file (overwrite previous ones)
// 3- load env values (overwrite previous ones)
func Load(configPath string) *Config {
	var config Config
	var k = koanf.New(".")

	// loading default variables
	if err := k.Load(confmap.Provider(DefaultConfig, "."), nil); err != nil {
		log.Fatalf("error loading default config: %v", err)
	}

	// loading file variables
	f := file.Provider(configPath)
	if err := k.Load(f, yaml.Parser()); err != nil {
		log.Fatalf("error loading file config: %v", err)
	}

	// loading environment variables
	if err := k.Load(env.Provider(".", env.Opt{
		Prefix: "WEATHERAPP_",
		TransformFunc: func(k, v string) (string, any) {
			// Transform the key convert any _ to .
			k = strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(k, "WEATHERAPP_")), "_", ".")

			// for multi-word keys such as 'WEATHERAPP_AUTH_SIGN__KEY' we use __ and then convert it to _
			k = strings.ReplaceAll(k, "..", "_")

			return k, v
		},
	}), nil); err != nil {
		log.Fatalf("error loading env config: %v", err)
	}

	// marshaling loaded config to config struct
	if err := k.Unmarshal("", &config); err != nil {
		log.Fatalf("error marshaling config: %v", err)
	}

	return &config
}
