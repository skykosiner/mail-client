package config

import (
	"encoding/json"
	"os"
	"path"
)

// TODO: THE PASSWORD SHOULD NOT BE STORED IN A PLAINTEXT JSON FORMAT IN THE FINAL THING
type Config struct {
	ImapAddress string `json:"imap_address"`
	SMTPAddress string `json:"smtp_address"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	ImapPort    string `json:"imap_port"`
}

func NewConfig() (Config, error) {
	var config Config

	configDir, err := os.UserConfigDir()
	if err != nil {
		return config, err
	}

	bytes, err := os.ReadFile(path.Join(configDir, "mail", "mail.json"))
	if err != nil {
		return config, err
	}

	if err := json.Unmarshal(bytes, &config); err != nil {
		return config, err
	}

	return config, nil
}
