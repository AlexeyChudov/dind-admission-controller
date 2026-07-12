package config

import (
	"log"
	"os"
	"time"

	yaml "gopkg.in/yaml.v3"
)

type TLSConfig struct {
	Ca   string `yaml:"ca_path"`
	Cert string `yaml:"cert_path"`
	Key  string `yaml:"key_path"`
}
type Config struct {
	HTTPserver `yaml:"http-server"`
	TLSConfig  `yaml:"tls"`
	Env        string `yaml:"env" env:"ENV" env-required:"true"`
	DockerHost string `yaml:"docker_host" env-required:"true"`
	PolicyPath string `yaml:"policy_path"`
}

type HTTPserver struct {
	Address     string        `yaml:"address" env-default:":8080"`
	Timeout     time.Duration `yaml:"timeout" env-default:"4s"`
	IdleTimeout time.Duration `yaml:"idle_timeout" env-default:"1m"`
}

func MustLoad() *Config {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		log.Fatal("CONFIG_PATH environment variable not set")
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("config file  does not exist %s", err)
	}

	var config Config
	rawConfig, err := os.ReadFile(configPath)
	if err != nil {
		log.Fatal(err)
	}
	if err := yaml.Unmarshal(rawConfig, &config); err != nil {
		log.Fatalf("failed to read config %s", err)
	}

	return &config
}
