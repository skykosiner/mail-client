package imap

import (
	"strings"

	"github.com/emersion/go-imap/v2/imapclient"
)

func GetEmailBody(email *imapclient.FetchMessageBuffer) []string {
	return strings.Split(string(email.BodySection[0].Bytes), "\n")
}

func GetEmailBySubject(emails []*imapclient.FetchMessageBuffer, subject string) *imapclient.FetchMessageBuffer {
	for _, email := range emails {
		if email.Envelope.Subject == subject {
			return email
		}
	}

	return nil
}
