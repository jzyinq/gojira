package main

import "strconv"

type entry struct {
	issueID     int
	minutes     int
	description string
}

// Issue IDs used by the sample worklogs, in the order of sampleIssues.
const (
	standup = 10001 + iota
	checkout
	emails
	search
	upgrade
	flaky
	reviews
)

// sampleIssues are the issues of a made-up web shop, most recently updated first.
func sampleIssues() []issue {
	samples := []struct{ key, summary, status string }{
		{"SHOP-100", "Standups and planning", "In Progress"},
		{"SHOP-142", "Checkout: support gift cards", "In Progress"},
		{"SHOP-138", "Order confirmation emails sent twice", "In Review"},
		{"SHOP-131", "Product search ignores typos", "In Progress"},
		{"OPS-57", "Upgrade PostgreSQL to 18", "In Progress"},
		{"OPS-61", "Fix flaky end-to-end tests", "To Do"},
		{"SHOP-101", "Code reviews", "In Progress"},
		{"SHOP-145", "Checkout: remember delivery address", "To Do"},
		{"SHOP-127", "Dark mode for the customer panel", "Done"},
		{"SHOP-119", "Checkout: show delivery date earlier", "Done"},
	}
	issues := make([]issue, len(samples))
	for i, s := range samples {
		issues[i] = issue{
			ID:     strconv.Itoa(standup + i),
			Key:    s.key,
			Fields: fields{Summary: s.summary, Status: status{Name: s.status}},
		}
	}
	return issues
}

// sampleToday is the day being edited in the demos: 5h 30m logged, 2h 30m missing.
var sampleToday = []entry{
	{standup, 30, "daily"},
	{checkout, 180, "balance lookup API"},
	{emails, 120, "reproduce and fix"},
}

// sampleDays are repeated over the past working days. Each adds up to 8h.
var sampleDays = [][]entry{
	{{standup, 30, "daily"}, {checkout, 330, "gift card form"}, {reviews, 120, ""}},
	{{standup, 30, "daily"}, {search, 450, "try trigram index"}},
	{{standup, 90, "sprint planning"}, {upgrade, 300, "staging migration"}, {reviews, 90, ""}},
	{{standup, 30, "daily"}, {flaky, 210, "wait for network idle"}, {search, 240, ""}},
	{{standup, 30, "daily"}, {checkout, 420, "validation and errors"}},
	{{standup, 60, "retro"}, {emails, 300, "queue retries"}, {reviews, 120, ""}},
}
