package config

import (
	"fmt"

	globalconfig "github.com/criptycpizza7/habit-tracker/common/config/global"
)

type DBConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"db_name"`
}

func sslmode() string {
	extras, ok := (*globalconfig.GlobalConfigMap())["extras"].(map[string]any)
	if !ok {
		return "allow"
	}
	debug, _ := extras["debug"].(bool)
	if debug {
		return "disable"
	} else {
		return "allow"
	}
}

func (c *DBConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host,
		c.Port,
		c.User,
		c.Password,
		c.DBName,
		sslmode(),
	)
}

func (c *DBConfig) ServiceName() string {
	return "db"
}
