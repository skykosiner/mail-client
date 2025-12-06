package imap

import (
	"net"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

type IMAP struct {
	C *imapclient.Client
}

// TODO: c needs to be defered and close at some point
func NewImap(host, port, username, password string) (IMAP, error) {
	var i IMAP
	cli, err := imapclient.DialTLS(net.JoinHostPort(host, port), nil)
	if err != nil {
		return i, err
	}

	if err := cli.Login(username, password).Wait(); err != nil {
		return i, err
	}

	i.C = cli

	return i, nil
}

func (i IMAP) FetchMailboxes() ([]*imap.ListData, error) {
	mailboxes, err := i.C.List("", "%", &imap.ListOptions{
		ReturnStatus: &imap.StatusOptions{
			NumMessages: true,
		},
	}).Collect()
	if err != nil {
		return mailboxes, err
	}

	return mailboxes, nil
}

func (i IMAP) SelectMailbox(name string) (*imap.SelectData, error) {
	return i.C.Select(name, nil).Wait()
}
