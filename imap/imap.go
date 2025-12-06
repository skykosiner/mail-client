package imap

import (
	"fmt"
	"net"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

type IMAP struct {
	c *imapclient.Client
}

func NewImap(host, port, username, password string) (IMAP, error) {
	var i IMAP
	cli, err := imapclient.DialTLS(net.JoinHostPort(host, port), nil)
	if err != nil {
		return i, err
	}

	defer cli.Close()

	if err := cli.Login(username, password).Wait(); err != nil {
		return i, err
	}

	i.c = cli

	return i, nil
}

func (i IMAP) FetchMailboxes() ([]*imap.ListData, error) {
	mailboxes, err := i.c.List("", "%", nil).Collect()
	if err != nil {
		return mailboxes, err
	}

	return mailboxes, nil
}
