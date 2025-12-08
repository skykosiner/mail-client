package main

import (
	"log/slog"
	"slices"
	"sort"
	"sync"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/emersion/go-imap/v2"
	"github.com/skykosiner/mail-client/config"
	im "github.com/skykosiner/mail-client/imap"
	"github.com/skykosiner/mail-client/tui"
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

	ch := make(chan *imap.Envelope, inboxMsgs)
	for j := 1; j < int(inboxMsgs); j++ {
		// TODO: look at SetSeq for a range??
		wg.Add(1)
		go func(j int) {
			defer wg.Done()
			GetSubject(i, j, ch)
		}(j)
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

	var items []list.Item
	for _, email := range emails {
		items = append(items, tui.NewItem(email.Subject, email.Date.String()))
	}

	slices.Reverse(items)

	m := tui.Model{
		List: list.New(items, list.NewDefaultDelegate(), 0, 0),
	}

	m.List.Title = "Inbox"

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		slog.Error("Error running TUI", "error", err)
		return
	}
}
