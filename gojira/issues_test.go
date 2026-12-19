package gojira

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestIssuesCommandErrors(t *testing.T) {
	failing := "" // "METHOD /path prefix" of the request that fails
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failing != "" && strings.HasPrefix(r.Method+" "+r.URL.Path, failing) {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/worklogs/user/") {
			_, _ = w.Write([]byte(`{"results": [{"tempoWorklogId": 7, "issue": {"id": 1}, "timeSpentSeconds": 3600,
				"startDate": "2026-12-18"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"issues": [{"id": "1", "key": "AB-1"}, {"id": "2", "key": "AB-2"}]}`))
	}))
	defer server.Close()

	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	Config = &Configuration{JiraUrl: server.URL, TempoUrl: server.URL, UpdateExistingWorklog: true}
	app.time, app.jiraClient, app.tempoClient = &now, NewJiraClient(), NewTempoClient()
	defer func() {
		Config, app.time, app.jiraClient, app.tempoClient = nil, nil, nil, nil
		app.workLogs, app.workLogsIssues = Worklogs{}, WorklogsIssues{}
	}()

	t.Run("fetches issues without duplicates", func(t *testing.T) {
		issues, err := fetchRecentIssues()
		assert.NoError(t, err)
		assert.Len(t, issues, 2)
	})

	t.Run("reports a failed update and keeps the logged time", func(t *testing.T) {
		failing = "PUT /worklogs/7"
		logged := issueChoice{Issue: Issue{Id: "1"}, Worklog: app.workLogs.logs[0]}
		assert.Error(t, withSpinner("", func() error { return saveIssueWorklog(logged, "2h", "") }))
		assert.Equal(t, 3600, app.workLogs.logs[0].TimeSpentSeconds)
	})

	t.Run("reports a failed create", func(t *testing.T) {
		failing = "POST /rest/api/2/issue/2/worklog"
		assert.Error(t, saveIssueWorklog(issueChoice{Issue: Issue{Id: "2"}}, "2h", ""))
		assert.Len(t, app.workLogs.logs, 1)
	})

	for _, request := range []string{"GET /worklogs/user/", "GET /rest/api/3/search/jql"} {
		t.Run("reports failed fetch "+request, func(t *testing.T) {
			failing = request
			_, err := fetchRecentIssues()
			assert.Error(t, err)
		})
	}
}

func TestNewIssueOptions(t *testing.T) {
	first := &Worklog{TimeSpentSeconds: 1800, Description: "review"}
	second := &Worklog{TimeSpentSeconds: 3600}
	first.Issue.Id, second.Issue.Id = 1, 1

	options := newIssueOptions([]Issue{{Id: "1", Key: "AB-1"}, {Id: "2", Key: "AB-2"}}, []*Worklog{first, second})

	assert.Len(t, options, 3)
	assert.Same(t, first, options[0].Value.Worklog)
	assert.Contains(t, options[0].Key, "30m")
	assert.Contains(t, options[0].Key, "(review)")
	assert.Same(t, second, options[1].Value.Worklog)
	assert.Contains(t, options[1].Key, "1h")
	assert.Nil(t, options[2].Value.Worklog)
}
