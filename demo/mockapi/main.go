// Command mockapi is an in-memory stand-in for the Jira and Tempo APIs, filled with made-up data.
// It exists to record the README demos (see demo/record.sh) and to try gojira without a real account.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	dateLayout = "2006-01-02"
	// latency makes the loaders visible for a moment, like with the real APIs.
	latency = 400 * time.Millisecond
)

type status struct {
	Name string `json:"name"`
}

type fields struct {
	Summary string `json:"summary"`
	Status  status `json:"status"`
}

type issue struct {
	ID     string `json:"id"`
	Key    string `json:"key"`
	Fields fields `json:"fields"`
}

type issueRef struct {
	ID int `json:"id"`
}

type worklog struct {
	TempoWorklogID   int      `json:"tempoWorklogId"`
	JiraWorklogID    int      `json:"jiraWorklogId"`
	Issue            issueRef `json:"issue"`
	TimeSpentSeconds int      `json:"timeSpentSeconds"`
	StartDate        string   `json:"startDate"`
	StartTime        string   `json:"startTime"`
	Description      string   `json:"description"`
}

type server struct {
	mu       sync.Mutex
	issues   []issue
	worklogs []worklog
	nextID   int
	holiday  string
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8099", "address to listen on")
	day := flag.String("day", time.Now().UTC().Format(dateLayout), "the partially logged day, days before it are full")
	flag.Parse()

	lastDay, err := time.Parse(dateLayout, *day)
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{Addr: *addr, Handler: newServer(lastDay).routes(), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("mock Jira and Tempo API on http://%s", *addr)
	log.Fatal(srv.ListenAndServe())
}

func newServer(lastDay time.Time) *server {
	s := &server{issues: sampleIssues(), nextID: 5000}
	workdaysBack := 0
	for day := lastDay.AddDate(0, 0, -1); day.After(lastDay.AddDate(0, -3, 0)); day = day.AddDate(0, 0, -1) {
		if day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
			continue
		}
		workdaysBack++
		switch workdaysBack {
		case overtimeDaysBack:
			s.addEntries(day, sampleOvertime)
		case holidayDaysBack:
			s.holiday = day.Format(dateLayout)
		case shortDaysBack:
			s.addEntries(day, sampleShortDay)
		default:
			s.addEntries(day, sampleDays[workdaysBack%len(sampleDays)])
		}
	}
	s.addEntries(lastDay, sampleToday)
	return s
}

func (s *server) addEntries(day time.Time, entries []entry) {
	for _, e := range entries {
		s.nextID++
		s.worklogs = append(s.worklogs, worklog{
			TempoWorklogID:   s.nextID,
			JiraWorklogID:    s.nextID,
			Issue:            issueRef{ID: e.issueID},
			TimeSpentSeconds: e.minutes * 60,
			StartDate:        day.Format(dateLayout),
			StartTime:        "09:00:00",
			Description:      e.description,
		})
	}
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	// Jira
	mux.HandleFunc("GET /rest/api/3/search/jql", s.searchIssues)
	mux.HandleFunc("GET /rest/api/2/issue/{issue}", s.getIssue)
	mux.HandleFunc("POST /rest/api/2/issue/{issue}/worklog", s.createWorklog)
	mux.HandleFunc("PUT /rest/api/2/issue/{issue}/worklog/{id}", s.updateWorklog)
	mux.HandleFunc("DELETE /rest/api/2/issue/{issue}/worklog/{id}", s.deleteWorklog)
	// Tempo
	mux.HandleFunc("GET /tempo/worklogs/user/{account}", s.listWorklogs)
	mux.HandleFunc("PUT /tempo/worklogs/{id}", s.updateWorklog)
	mux.HandleFunc("DELETE /tempo/worklogs/{id}", s.deleteWorklog)
	// date.nager.at
	mux.HandleFunc("GET /holidays/{year}/{country}", s.listHolidays)
	return mux
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Print(err)
	}
}

// findIssue returns the index of the issue with the given key or numeric ID, or -1.
func (s *server) findIssue(keyOrID string) int {
	return slices.IndexFunc(s.issues, func(i issue) bool { return i.Key == keyOrID || i.ID == keyOrID })
}

func (s *server) getIssue(w http.ResponseWriter, r *http.Request) {
	index := s.findIssue(r.PathValue("issue"))
	if index < 0 {
		http.Error(w, "issue does not exist", http.StatusNotFound)
		return
	}
	// gojira lists worklogs in the order the issue details arrive, so answer in a fixed order.
	time.Sleep(time.Duration(index+1) * 30 * time.Millisecond)
	writeJSON(w, http.StatusOK, s.issues[index])
}

var (
	keysJQL = regexp.MustCompile(`key in \(([^)]*)\)`)
	textJQL = regexp.MustCompile(`text ~ "([^"]*)"`)
)

// searchIssues understands only the JQL that gojira sends. Anything else returns all issues.
func (s *server) searchIssues(w http.ResponseWriter, r *http.Request) {
	time.Sleep(latency)
	jql := r.URL.Query().Get("jql")
	matches := func(issue) bool { return true }
	if m := keysJQL.FindStringSubmatch(jql); m != nil {
		ids := strings.Split(m[1], ",")
		matches = func(i issue) bool { return slices.Contains(ids, i.ID) }
	} else if m := textJQL.FindStringSubmatch(jql); m != nil {
		text := strings.ToLower(m[1])
		matches = func(i issue) bool { return strings.Contains(strings.ToLower(i.Key+" "+i.Fields.Summary), text) }
	}

	found := []issue{}
	for _, i := range s.issues {
		if matches(i) {
			found = append(found, i)
		}
	}
	if limit, err := strconv.Atoi(r.URL.Query().Get("maxResults")); err == nil && len(found) > limit {
		found = found[:limit]
	}
	writeJSON(w, http.StatusOK, map[string]any{"issues": found, "total": len(found)})
}

func (s *server) listHolidays(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, []map[string]string{{
		"date": s.holiday, "localName": "Demo Day", "name": "Demo Day", "countryCode": r.PathValue("country"),
	}})
}

func (s *server) listWorklogs(w http.ResponseWriter, r *http.Request) {
	time.Sleep(latency)
	from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
	s.mu.Lock()
	defer s.mu.Unlock()
	found := []worklog{}
	for _, wl := range s.worklogs {
		if wl.StartDate >= from && wl.StartDate <= to {
			found = append(found, wl)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": found})
}

func (s *server) createWorklog(w http.ResponseWriter, r *http.Request) {
	time.Sleep(latency)
	var body struct{ TimeSpent, Started, Comment string }
	index := s.findIssue(r.PathValue("issue"))
	err := json.NewDecoder(r.Body).Decode(&body)
	// Jira writes 1h30m as "1h 30m", which is a Go duration without the space.
	spent, spentErr := time.ParseDuration(strings.ReplaceAll(body.TimeSpent, " ", ""))
	if index < 0 || err != nil || spentErr != nil || len(body.Started) < len(dateLayout) {
		http.Error(w, "invalid worklog", http.StatusBadRequest)
		return
	}
	issueID, _ := strconv.Atoi(s.issues[index].ID)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	s.worklogs = append(s.worklogs, worklog{
		TempoWorklogID:   s.nextID,
		JiraWorklogID:    s.nextID,
		Issue:            issueRef{ID: issueID},
		TimeSpentSeconds: int(spent.Seconds()),
		StartDate:        body.Started[:len(dateLayout)],
		StartTime:        "09:00:00",
		Description:      body.Comment,
	})
	writeJSON(w, http.StatusCreated, map[string]any{
		"id": strconv.Itoa(s.nextID), "timeSpentSeconds": int(spent.Seconds()),
	})
}

// findWorklog returns the index of the worklog named in the path, or -1. Jira and Tempo IDs are the same here.
func (s *server) findWorklog(r *http.Request) int {
	return slices.IndexFunc(s.worklogs, func(wl worklog) bool {
		return strconv.Itoa(wl.TempoWorklogID) == r.PathValue("id")
	})
}

func (s *server) updateWorklog(w http.ResponseWriter, r *http.Request) {
	time.Sleep(latency)
	// Tempo calls the text description, Jira calls it comment.
	var body struct {
		TimeSpentSeconds     int
		Description, Comment string
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.findWorklog(r)
	if index < 0 {
		http.Error(w, "worklog does not exist", http.StatusNotFound)
		return
	}
	s.worklogs[index].TimeSpentSeconds = body.TimeSpentSeconds
	s.worklogs[index].Description = body.Description + body.Comment
	writeJSON(w, http.StatusOK, s.worklogs[index])
}

func (s *server) deleteWorklog(w http.ResponseWriter, r *http.Request) {
	time.Sleep(latency)
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.findWorklog(r)
	if index < 0 {
		http.Error(w, "worklog does not exist", http.StatusNotFound)
		return
	}
	s.worklogs = slices.Delete(s.worklogs, index, index+1)
	w.WriteHeader(http.StatusNoContent)
}
