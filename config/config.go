package config

import "github.com/spf13/viper"

type Config struct {
	FromEmail         string `mapstructure:"FROM_EMAIL"`
	FromEmailPassword string `mapstructure:"FROM_EMAIL_PASSWORD"`
	SMTPHost          string `mapstructure:"SMTP_HOST"`
	SMTPPort          string `mapstructure:"SMTP_PORT"`
}

func LoadConfig(path string) (config Config, err error) {
	viper.AddConfigPath(path)
	viper.SetConfigName("app.env")
	viper.SetConfigType("env")
	viper.AutomaticEnv()
	if err = viper.ReadInConfig(); err != nil {
		return config, err
	}

	err = viper.Unmarshal(&config)
	return
}
