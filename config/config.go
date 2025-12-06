package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	ImapAddress string `json:"imap_address"`
	SMTPAddress string `json:"smtp_address"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	Port        int    `json:"port"`
}

func NewConfig() (Config, error) {
	var config Config

	configDir, err := os.UserConfigDir()
	if err != nil {
		return config, err
	}

	bytes, err := os.ReadFile(configDir)
	if err != nil {
		return config, err
	}

	if err := json.Unmarshal(bytes, &config); err != nil {
		return config, err
	}

	return config, nil
}
