package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/criptycpizza7/habit-tracker/common"
	globalconfig "github.com/criptycpizza7/habit-tracker/common/config/global"
	"go.yaml.in/yaml/v3"
)

type IConfig interface {
	ServiceName() string
}

func path() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	path := filepath.Join(wd, common.CONFIG_PATH)
	return path, nil
}

func loadRawConfig(config_path string) {
	config_path, err := path()
	if err != nil {
		panic(err)
	}

	raw_full_config, err := os.ReadFile(config_path)
	if err != nil {
		panic(err)
	}

	config_map := make(map[string]any)
	err = yaml.Unmarshal(raw_full_config, &config_map)
	if err != nil {
		panic(err)
	}

	globalconfig.SetGlobalConfigMap(&config_map)
}

func loadServiceConfig(service_name string) ([]byte, error) {
	config_map := *globalconfig.GlobalConfigMap()

	raw_config_map, ok := config_map[service_name].(map[string]any)
	if !ok {
		return []byte(""), fmt.Errorf("service config %s not found", service_name)
	}

	raw_config, err := yaml.Marshal(raw_config_map)
	if err != nil {
		return []byte(""), err
	}
	return raw_config, nil
}

func MustLoadConfig(config IConfig) {

	if globalconfig.GlobalConfigMap() == nil {
		loadRawConfig(config.ServiceName())
	}

	raw_config, err := loadServiceConfig(config.ServiceName())
	if err != nil {
		panic(err)
	}

	err = yaml.Unmarshal(raw_config, config)
	if err != nil {
		panic(err)
	}
}
