package gojira

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/charmbracelet/huh/spinner"
	"github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"
)

var AppAsciiArt = fmt.Sprintf(""+
	"   _____       _ _           \n"+
	"  / ____|     (_|_)          \n"+
	" | |  __  ___  _ _ _ __ __ _ \n"+
	" | | |_ |/ _ \\| | | '__/ _` |\n"+
	" | |__| | (_) | | | | | (_| |\n"+
	"  \\_____|\\___/| |_|_|  \\__,_|\n"+
	"             _/ |     v%s \n"+
	"            |__/             \n\n", projectVersion)

var WorklogsCommand = &cli.Command{
	Name:  "worklogs",
	Usage: "Edit your today's work log",
	Action: func(c *cli.Context) error {
		newUi()
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			loadWorklogs()
		}()
		wg.Add(1)
		go func() {
			defer wg.Done()
			countryCode, err := GetCountryFromLCTime(os.Getenv("LC_TIME"))
			if err != nil {
				logrus.Error("getting country code from LC_TIME failed:" + err.Error())
			}
			app.holidays, err = NewHolidays(countryCode)
			if err != nil {
				logrus.Error("fetching national holidays failed:" + err.Error())
			}
		}()
		wg.Wait()
		err := app.ui.app.Run()
		if err != nil {
			return err
		}

		return nil
	},
}

func NewWorklogIssues() error {
	// goroutine awesomeness
	var err error
	startDate, endDate := MonthRange(app.time)
	if app.workLogsIssues.startDate.Equal(startDate) && app.workLogsIssues.endDate.Equal(endDate) {
		return nil
	}
	if !app.workLogsIssues.startDate.Equal(startDate) || !app.workLogsIssues.endDate.Equal(endDate) {
		app.ui.loaderView.Show("Fetching worklogs...")
		app.workLogs, err = GetWorklogs(MonthRange(app.time))
		app.ui.loaderView.Hide()
		if err != nil {
			return err
		}
		app.ui.calendar.update()
		app.ui.summary.update()
	}
	app.workLogsIssues.startDate = startDate
	app.workLogsIssues.endDate = endDate
	app.workLogsIssues.issues = []WorklogIssue{}
	waitGroup := sync.WaitGroup{}
	var errors []error
	var mu sync.Mutex
	errCh := make(chan error, len(app.workLogs.logs))
	for i := range app.workLogs.logs {
		waitGroup.Add(1)
		go func(workLog *Worklog) {
			defer waitGroup.Done()
			issue, err := app.jiraClient.GetIssue(strconv.Itoa(workLog.Issue.Id))
			if err != nil {
				errCh <- err // Send the error to the channel.
				return
			}
			mu.Lock()
			app.workLogsIssues.issues = append(app.workLogsIssues.issues, WorklogIssue{Worklog: workLog, Issue: issue})
			mu.Unlock()
		}(app.workLogs.logs[i])
	}
	waitGroup.Wait()
	close(errCh)
	// Collect all the errors.
	for err := range errCh {
		errors = append(errors, err)
	}
	if len(errors) > 0 {
		return errors[0]
	}
	return nil
}

// fetchRecentIssues returns issues with time logged today followed by the latest updated ones, without duplicates.
// It also loads today's worklogs into the app state.
func fetchRecentIssues() ([]Issue, error) {
	var issuesWithWorkLogs []Issue
	var latestIssues JQLResponse
	var worklogsErr, latestErr error
	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {
		defer wg.Done()
		app.workLogs, worklogsErr = GetWorklogs(DayRange(app.time))
		if worklogsErr != nil {
			return
		}
		issuesWithWorkLogs, worklogsErr = GetIssuesWithWorklogs(app.workLogs.logs)
	}()
	go func() {
		defer wg.Done()
		latestIssues, latestErr = app.jiraClient.GetLatestIssues()
		logrus.Infof("Last tickets: %v", latestIssues.Issues)
	}()
	wg.Wait()
	if err := errors.Join(worklogsErr, latestErr); err != nil {
		return nil, err
	}

	var recentIssues []Issue
	uniqueIssueKeys := map[string]bool{}
	for _, issue := range append(issuesWithWorkLogs, latestIssues.Issues...) {
		if !uniqueIssueKeys[issue.Key] {
			uniqueIssueKeys[issue.Key] = true
			recentIssues = append(recentIssues, issue)
		}
	}
	return recentIssues, nil
}

// saveIssueWorklog sets the time of the chosen worklog, or logs time on the issue if it has none today.
func saveIssueWorklog(choice issueChoice, timeSpent, description string) error {
	if err := validateTimeSpent(timeSpent); err != nil {
		return err
	}
	if choice.Worklog != nil {
		return choice.Worklog.Update(timeSpent, description)
	}
	return choice.Issue.LogWork(app.time, timeSpent, description)
}

// withSpinner runs fn behind a spinner and returns its error, or the one of the spinner.
func withSpinner(title string, fn func() error) error {
	var fnErr error
	err := spinner.New().Title(title).Action(func() { fnErr = fn() }).Run()
	return errors.Join(err, fnErr)
}

var IssuesCommand = &cli.Command{
	Name:  "issues",
	Usage: "Show recent issues",
	Action: func(context *cli.Context) error {
		var recentIssues []Issue
		err := withSpinner("Fetching issues...", func() (err error) {
			recentIssues, err = fetchRecentIssues()
			return err
		})
		if err != nil {
			return err
		}
		choice, timeSpent, description, err := IssueWorklogForm(recentIssues, app.workLogs.logs)
		if err != nil {
			return err
		}
		err = withSpinner("Logging work...", func() error {
			return saveIssueWorklog(choice, timeSpent, description)
		})
		if err != nil {
			return err
		}
		fmt.Printf("Successfully logged %s to ticket %s\n", timeSpent, choice.Issue.Key)
		fmt.Printf("Time logged for today: %s\n", FormatTimeSpent(CalculateTimeSpent(app.workLogs.logs)))
		return nil
	},
}

var ViewIssueCommand = &cli.Command{
	Name:   "view",
	Usage:  "View issue in browser",
	Action: ViewIssueInBrowserAction,
}

// resolveLogArgs returns the issue key and time spent from the two CLI positional
// args and a pre-resolved git branch issue key. When arg0 contains an issue key
// it is used as the issue with arg1 as time; otherwise gitIssueKey is the issue
// and arg0 is treated as the time (allowing `gojira log 30m` when on a Jira branch).
func resolveLogArgs(arg0, arg1, gitIssueKey string) (issueKey, timeSpent string) {
	if key := FindIssueKeyInString(arg0); key != "" {
		return key, arg1
	}
	return gitIssueKey, arg0
}

// logTodaysWork loads today's worklogs first, so that time is added to an existing worklog of the issue.
func logTodaysWork(issue Issue, timeSpent, description string) error {
	if err := validateTimeSpent(timeSpent); err != nil {
		return err
	}
	worklogs, err := GetWorklogs(DayRange(app.time))
	if err != nil {
		return err
	}
	app.workLogs = worklogs
	return issue.LogWork(app.time, timeSpent, description)
}

// logWorkToday logs time with a spinner and prints the result.
func logWorkToday(issue Issue, timeSpent, description string) error {
	err := withSpinner("Logging work...", func() error {
		return logTodaysWork(issue, timeSpent, description)
	})
	if err != nil {
		return err
	}
	fmt.Printf("Successfully logged %s to ticket %s\n", timeSpent, issue.Key)
	return nil
}

var LogWorkCommand = &cli.Command{
	Name:      "log",
	Usage:     "Log work to specified issue",
	ArgsUsage: "[ISSUE] [TIME_SPENT]",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:    "message",
			Aliases: []string{"m"},
			Usage:   "Optional worklog description",
		},
	},
	Action: func(context *cli.Context) error {
		issueKey, timeSpent := resolveLogArgs(
			context.Args().Get(0),
			context.Args().Get(1),
			GetTicketFromGitBranch(),
		)
		if issueKey == "" {
			return fmt.Errorf("no issue key given / detected in git branch")
		}
		issue, err := app.jiraClient.GetIssue(issueKey)
		if err != nil {
			return err
		}
		description := context.String("message")
		if timeSpent == "" {
			timeSpent, description, err = InputTimeSpentForm(issue, "", description)
			if err != nil {
				return err
			}
		}
		return logWorkToday(issue, timeSpent, description)
	},
}

var DefaultAction = func(c *cli.Context) error {
	if c.Args().Get(0) != "" {
		fmt.Printf("Command not found: %v\n", c.Args().Get(0))
		os.Exit(1)
	}
	ticketFromBranch := ResolveIssueKey(c)
	if ticketFromBranch != "" {
		c.App.Metadata["JiraIssue"] = ticketFromBranch
		fmt.Printf("Detected possible ticket in git branch name - %s\n", ticketFromBranch)
		action, err := SelectActionForm([]string{"Log Work", "View Issue"})
		if err != nil {
			fmt.Printf("Prompt failed %v\n", err)
			return nil
		}
		fmt.Printf("You choose %q\n", action)
		if action == "Log Work" {
			return GitOrIssueListAction(c) //fixme pass resolved Issue in context
		}
		if action == "View Issue" {
			return ViewIssueInBrowserAction(c) //fixme pass resolved Issue in context
		}
	}

	return GitOrIssueListAction(c)
}

var GitOrIssueListAction = func(c *cli.Context) error {
	issueKey := ResolveIssueKey(c)
	if issueKey != "" {
		issue, err := app.jiraClient.GetIssue(issueKey)
		if err != nil {
			return err
		}
		timeSpent, description, err := InputTimeSpentForm(issue, "", "")
		if err != nil {
			return nil
		}
		return logWorkToday(issue, timeSpent, description)
	}

	err := IssuesCommand.Action(c)
	if err != nil {
		return err
	}
	return nil
}

var ViewIssueInBrowserAction = func(c *cli.Context) error {
	issueKey := ResolveIssueKey(c)
	if issueKey != "" {
		OpenURL(fmt.Sprintf("%s/browse/%s", Config.JiraUrl, issueKey))
	}
	return nil
}

// logOrUpdateWork handles the API interaction for logging work. It either updates
// an existing worklog for the same issue on the same day, or creates a new one.
// Returns the newly created worklog, or nil if an existing one was updated in place.
// When updating in place, a non-empty description replaces the existing one.
func logOrUpdateWork(
	issue Issue, logTime *time.Time, timeSpent, description string, worklogs *Worklogs,
) (*Worklog, error) {
	logrus.Infof("Logging %s of time to ticket %s at %s", timeSpent, issue.Key, logTime)
	todayWorklog, err := worklogs.LogsOnDate(logTime)
	if err != nil {
		return nil, err
	}
	if Config.UpdateExistingWorklog {
		for index, workLog := range todayWorklog {
			if strconv.Itoa(workLog.Issue.Id) == issue.Id {
				timeSpentSum := FormatTimeSpent(TimeSpentToSeconds(timeSpent) + workLog.TimeSpentSeconds)
				if description == "" {
					description = workLog.Description
				}
				err := todayWorklog[index].Update(timeSpentSum, description)
				if err != nil {
					return nil, err
				}
				return nil, nil // existing worklog updated in place
			}
		}
	}
	worklog, err := NewWorklog(issue.GetIdAsInt(), logTime, timeSpent, description)
	if err != nil {
		return nil, err
	}
	return &worklog, nil
}

// LogWork logs time to an issue and updates global app state.
func (issue Issue) LogWork(logTime *time.Time, timeSpent, description string) error {
	worklog, err := logOrUpdateWork(issue, logTime, timeSpent, description, &app.workLogs)
	if err != nil {
		return err
	}
	if worklog != nil {
		app.mu.Lock()
		app.workLogs.logs = append(app.workLogs.logs, worklog)
		app.workLogsIssues.issues = append(app.workLogsIssues.issues, WorklogIssue{Issue: issue, Worklog: worklog})
		app.mu.Unlock()
	}
	return nil
}

var ConfigCommand = &cli.Command{
	Name:  "config",
	Usage: "configuration help",
	Action: func(context *cli.Context) error {
		//nolint:lll
		fmt.Print(`gojira needs a couple of env variables right now that you have to configure:
#1 Export below values in your .bashrc / .zshrc / .profile file:

export GOJIRA_JIRA_INSTANCE_URL="https://<INSTANCE>.atlassian.net"
export GOJIRA_JIRA_LOGIN="your@email.com"
export GOJIRA_JIRA_TOKEN= generate it at https://id.atlassian.com/manage-profile/security/api-tokens
export GOJIRA_TEMPO_TOKEN= generate it at https://<INSTANCE>.atlassian.net/plugins/servlet/ac/io.tempo.jira/tempo-app#!/configuration/api-integration

#2 Now we need to fetch one last env variable using previously saved values:
export GOJIRA_JIRA_ACCOUNT_ID= fetch it using this curl: 
curl --request GET \
  --url "$GOJIRA_JIRA_INSTANCE_URL/rest/api/3/user/bulk/migration?username=$GOJIRA_JIRA_LOGIN" \
  --header "Authorization: Basic $(echo -n $GOJIRA_JIRA_LOGIN:$GOJIRA_JIRA_TOKEN | base64)"

Save it and you should ready to go!

#3 Optionally, customize how time spent is calculated by creating
~/.config/gojira/config.yaml (respects $XDG_CONFIG_HOME):

excludedIssues:
  - PPURLOP-4

Time logged against these issue keys is excluded entirely from the total
time spent shown in the worklogs summary (neither added nor subtracted).
`)
		return nil
	},
}
