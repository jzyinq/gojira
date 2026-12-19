package gojira

import (
	"fmt"
	"os"

	"github.com/sirupsen/logrus"
)

func GetEnv(key string) (string, error) {
	env, found := os.LookupEnv(key)
	if !found || env == "" {
		return "", fmt.Errorf("env %s is not set - run `gojira config` for help", key)
	}
	return env, nil
}

type Configuration struct {
	JiraUrl, JiraLogin, JiraToken, TempoUrl, TempoToken, JiraAccountId string
	UpdateExistingWorklog                                              bool
	ExcludedIssues                                                     []string
}

var Config *Configuration

const (
	envJiraInstanceURL = "GOJIRA_JIRA_INSTANCE_URL"
	envJiraLogin       = "GOJIRA_JIRA_LOGIN"
	envJiraToken       = "GOJIRA_JIRA_TOKEN" //nolint:gosec
	envJiraAccountID   = "GOJIRA_JIRA_ACCOUNT_ID"
	envTempoToken      = "GOJIRA_TEMPO_TOKEN" //nolint:gosec
	envTempoURL        = "GOJIRA_TEMPO_URL"
	envHolidaysURL     = "GOJIRA_HOLIDAYS_URL"
	defaultTempoURL    = "https://api.tempo.io/4"
	defaultHolidaysURL = "https://date.nager.at/api/v3/PublicHolidays"
)

func PrepareConfig() error {
	jiraUrl, err := GetEnv(envJiraInstanceURL)
	if err != nil {
		return err
	}
	jiraLogin, err := GetEnv(envJiraLogin)
	if err != nil {
		return err
	}
	jiraToken, err := GetEnv(envJiraToken)
	if err != nil {
		return err
	}
	jiraAccountId, err := GetEnv(envJiraAccountID)
	if err != nil {
		return err
	}
	tempoToken, err := GetEnv(envTempoToken)
	if err != nil {
		return err
	}

	tempoUrl := os.Getenv(envTempoURL)
	if tempoUrl == "" {
		tempoUrl = defaultTempoURL
	}

	userConfig, err := LoadUserConfig()
	if err != nil {
		logrus.Warnf("failed to load user config: %v", err)
		userConfig = &UserConfig{}
	}

	Config = &Configuration{
		JiraUrl:               jiraUrl,
		JiraLogin:             jiraLogin,
		JiraToken:             jiraToken,
		JiraAccountId:         jiraAccountId,
		TempoUrl:              tempoUrl,
		TempoToken:            tempoToken,
		UpdateExistingWorklog: true,
		ExcludedIssues:        userConfig.ExcludedIssues,
	}
	return nil
}
