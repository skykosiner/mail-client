package main

import (
	"fmt"
	"log/slog"
	"sort"
	"sync"

	"github.com/emersion/go-imap/v2"
	"github.com/skykosiner/mail-client/config"
	im "github.com/skykosiner/mail-client/imap"
)

func GetSubject(i im.IMAP, j int, ch chan *imap.Envelope) {
	seqSet := imap.SeqSetNum(uint32(j))
	fetchOptions := &imap.FetchOptions{Envelope: true}
	messages, err := i.C.Fetch(seqSet, fetchOptions).Collect()
	if err != nil {
		slog.Error("Error getting message", "error", err)
		return
	}
	ch <- messages[0].Envelope
	// slog.Info("subject of first message in INBOX", "subject", messages[0].Envelope.Subject)
}

func main() {
	c, err := config.NewConfig()
	if err != nil {
		slog.Error("Error reading config", "error", err)
		return
	}

	i, err := im.NewImap(c.ImapAddress, c.ImapPort, c.Username, c.Password)
	if err != nil {
		slog.Error("Error connecting to IMAP", "error", err)
		return
	}

	// mailboxes, err := i.FetchMailboxes()
	// if err != nil {
	// 	slog.Error("Error getting mailboxes", "error", err)
	// 	return
	// }

	inbox, err := i.SelectMailbox("INBOX")
	if err != nil {
		slog.Error("Error sellecting inbox", "error", nil)
		return
	}

	inboxMsgs := inbox.NumMessages

	var wg sync.WaitGroup

	ch := make(chan *imap.Envelope, 1024)
	for j := 1; j < int(inboxMsgs); j++ {
		// TODO: look at SetSeq for a range??
		wg.Go(func() {
			GetSubject(i, j, ch)
		})
	}

	wg.Wait()
	close(ch)

	var emails []*imap.Envelope

	for item := range ch {
		emails = append(emails, item)
	}

	sort.Slice(emails, func(i, j int) bool {
		return emails[i].Date.Before(emails[j].Date)
	})

	for _, email := range emails {
		fmt.Println(email.Subject, email.Date)
	}
}
