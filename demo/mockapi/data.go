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

const (
	inProgress = "In Progress"
	daily      = "daily"
)

// Special days, counted in working days before the last one. They show the other calendar colors.
const (
	overtimeDaysBack = 2
	holidayDaysBack  = 3
	shortDaysBack    = 6
)

// sampleIssues are the issues of a made-up web shop, most recently updated first.
func sampleIssues() []issue {
	samples := []struct{ key, summary, status string }{
		{"SHOP-100", "Standups and planning", inProgress},
		{"SHOP-142", "Checkout: support gift cards", inProgress},
		{"SHOP-138", "Order confirmation emails sent twice", "In Review"},
		{"SHOP-131", "Product search ignores typos", inProgress},
		{"OPS-57", "Upgrade PostgreSQL to 18", inProgress},
		{"OPS-61", "Fix flaky end-to-end tests", "To Do"},
		{"SHOP-101", "Code reviews", inProgress},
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

// sampleToday is the day being edited in the demos: 6h 30m logged, 1h of it on the wrong ticket.
var sampleToday = []entry{
	{standup, 30, daily},
	{checkout, 180, "balance lookup API"},
	{emails, 120, "reproduce and fix"},
	{reviews, 60, "oops, wrong ticket"},
}

// sampleOvertime adds up to 9h, sampleShortDay to 7h.
var (
	sampleOvertime = []entry{{standup, 30, daily}, {upgrade, 510, "production migration"}}
	sampleShortDay = []entry{{standup, 30, daily}, {flaky, 390, "wait for network idle"}}
)

// sampleDays are repeated over the past working days. Each adds up to 8h.
var sampleDays = [][]entry{
	{{standup, 30, daily}, {checkout, 330, "gift card form"}, {reviews, 120, ""}},
	{{standup, 30, daily}, {search, 450, "try trigram index"}},
	{{standup, 90, "sprint planning"}, {upgrade, 300, "staging migration"}, {reviews, 90, ""}},
	{{standup, 30, daily}, {flaky, 210, "wait for network idle"}, {search, 240, ""}},
	{{standup, 30, daily}, {checkout, 450, "validation and errors"}},
	{{standup, 60, "retro"}, {emails, 300, "queue retries"}, {reviews, 120, ""}},
}
