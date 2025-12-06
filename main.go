package main

import (
	"fmt"
	"log/slog"

	"github.com/skykosiner/mail-client/config"
	"github.com/skykosiner/mail-client/imap"
)

func main() {
	c, err := config.NewConfig()
	if err != nil {
		slog.Error("Error reading config", "error", err)
		return
	}


	if err := imap.ConnectToImap(c.ImapAddress, c.ImapPort, c.Username, c.Password); err != nil {
		slog.Error("Error connecting to IMAP", "error", err)
		return
	}

	fmt.Println(c)
}
