package config

type TelegramConfig struct {
	Token string `yaml:"token"`
}

func (c *TelegramConfig) ServiceName() string {
	return "telegram"
}
