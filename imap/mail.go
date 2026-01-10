package imap

import (
	"log/slog"
	"strings"

	"github.com/emersion/go-imap/v2/imapclient"
)

func GetEmailBody(email *imapclient.FetchMessageBuffer) []string {
	slog.Info("body", "body section", email.BodySection[0].Section.Specifier)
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
