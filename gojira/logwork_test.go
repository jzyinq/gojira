package gojira

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestLogTodaysWork(t *testing.T) {
	var requests []string
	tempoStatus := http.StatusOK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.Method {
		case http.MethodGet:
			w.WriteHeader(tempoStatus)
			_, _ = w.Write([]byte(`{"results": [{"tempoWorklogId": 7, "jiraWorklogId": 8, "issue": {"id": 123},
				"timeSpentSeconds": 3600, "startDate": "2026-12-18", "description": "old"}]}`))
		case http.MethodPost:
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id": "9", "timeSpentSeconds": 1800}`))
		}
	}))
	defer server.Close()

	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	Config = &Configuration{JiraUrl: server.URL, TempoUrl: server.URL, UpdateExistingWorklog: true}
	app.time, app.jiraClient, app.tempoClient = &now, NewJiraClient(), NewTempoClient()
	defer func() {
		Config, app.time, app.jiraClient, app.tempoClient = nil, nil, nil, nil
		app.workLogs, app.workLogsIssues = Worklogs{}, WorklogsIssues{}
	}()

	t.Run("adds time to today's worklog of the issue", func(t *testing.T) {
		requests = nil
		assert.NoError(t, logTodaysWork(Issue{Id: "123"}, "30m", ""))
		assert.Equal(t, "PUT /worklogs/7", requests[len(requests)-1])
		assert.Len(t, app.workLogs.logs, 1)
		assert.Equal(t, 5400, app.workLogs.logs[0].TimeSpentSeconds)
		assert.Equal(t, "old", app.workLogs.logs[0].Description)
	})

	t.Run("creates a worklog for another issue", func(t *testing.T) {
		requests = nil
		assert.NoError(t, logTodaysWork(Issue{Id: "456"}, "30m", "new"))
		assert.Equal(t, "POST /rest/api/2/issue/456/worklog", requests[len(requests)-1])
		assert.Len(t, app.workLogs.logs, 2)
	})

	for _, timeSpent := range []string{"", "nonsense", "1h nonsense", "0m"} {
		t.Run("rejects time spent "+timeSpent, func(t *testing.T) {
			requests = nil
			assert.Error(t, logTodaysWork(Issue{Id: "123"}, timeSpent, "new"))
			assert.Empty(t, requests)
		})
	}

	t.Run("logs nothing when today's worklogs can't be loaded", func(t *testing.T) {
		requests = nil
		tempoStatus = http.StatusInternalServerError
		assert.Error(t, logTodaysWork(Issue{Id: "123"}, "30m", ""))
		assert.Len(t, requests, 1)
	})
}
