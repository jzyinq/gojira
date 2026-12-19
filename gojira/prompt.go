package gojira

import (
	"errors"
	"fmt"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/huh"
	"regexp"
)

var timeSpentValidationRegex = regexp.MustCompile(`^(([0-9]+)h)?\s?(([0-9]+)m)?$`)

func SelectActionForm(actions []string) (string, error) {
	formOptions := make([]huh.Option[string], len(actions))
	for i, action := range actions {
		formOptions[i] = huh.NewOption(action, action)
	}
	chosenAction := ""

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Choose action").
				Options(formOptions...).
				Value(&chosenAction),
		),
	)
	form.WithTheme(huh.ThemeDracula())
	err := form.Run()
	if err != nil {
		return chosenAction, err
	}

	return chosenAction, nil
}

func newDescriptionInput(description *string) *huh.Input {
	return huh.NewInput().
		Title("Description").
		Placeholder("optional").
		Value(description)
}

// validateTimeSpent checks that the whole input is a time like 1h30m and is more than zero.
func validateTimeSpent(timeSpent string) error {
	if !timeSpentValidationRegex.MatchString(timeSpent) || TimeSpentToSeconds(timeSpent) == 0 {
		return fmt.Errorf("invalid time spent %q - try 1h / 1h30m / 30m", timeSpent)
	}
	return nil
}

// issueChoice is a row of the issue list. Worklog is nil when no time was logged on the issue today.
type issueChoice struct {
	Issue   Issue
	Worklog *Worklog
}

// newIssueOptions lists every worklog of an issue separately, so that each one can be edited on its own.
func newIssueOptions(issues []Issue, worklogs []*Worklog) []huh.Option[issueChoice] {
	var options []huh.Option[issueChoice]
	for _, issue := range issues {
		issueWorklogs := findWorklogsByIssue(worklogs, issue)
		if len(issueWorklogs) == 0 {
			label := fmt.Sprintf("%-8s %-10s - %s", "", issue.Key, issue.Fields.Summary)
			options = append(options, huh.NewOption(label, issueChoice{Issue: issue}))
		}
		for _, worklog := range issueWorklogs {
			label := fmt.Sprintf("%-8s %-10s - %s",
				FormatTimeSpent(worklog.TimeSpentSeconds), issue.Key, issue.Fields.Summary)
			if len(issueWorklogs) > 1 && worklog.Description != "" {
				label += " " + formatDescription(worklog.Description)
			}
			options = append(options, huh.NewOption(label, issueChoice{Issue: issue, Worklog: worklog}))
		}
	}
	return options
}

func IssueWorklogForm(issues []Issue, worklogs []*Worklog) (issueChoice, string, string, error) {
	chosen := issueChoice{}
	timeSpent := ""
	description := ""
	descriptionInput := newDescriptionInput(&description)
	timeSpentInput := huh.NewInput().
		Title("Log time").
		Placeholder("1h / 1h30m / 30m").
		Value(&timeSpent).
		Validate(func(input string) error {
			match := timeSpentValidationRegex.MatchString(input)
			if !match {
				return errors.New("invalid timeSpent format - try 1h / 1h30m / 30m")
			}
			return nil
		})
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[issueChoice]().
				Title("Choose issue").
				Description(fmt.Sprintf("Time logged for today: %s", FormatTimeSpent(CalculateTimeSpent(worklogs)))).
				Options(newIssueOptions(issues, worklogs)...).
				Value(&chosen).
				Validate(func(choice issueChoice) error {
					// it's more like a "prepare next input" function
					timeSpent = ""
					description = ""
					if choice.Worklog != nil {
						timeSpent = FormatTimeSpent(choice.Worklog.TimeSpentSeconds)
						description = choice.Worklog.Description
					}
					timeSpentInput.Value(&timeSpent)
					descriptionInput.Value(&description)
					timeSpentInput.Description(fmt.Sprintf("%s %s", choice.Issue.Key, choice.Issue.Fields.Summary))
					return nil
				}),
		),
		huh.NewGroup(timeSpentInput, descriptionInput),
	)
	form.WithTheme(huh.ThemeDracula())
	customizedKeyMap := huh.NewDefaultKeyMap()
	customizedKeyMap.Input.Prev = key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back"))

	// merge NewDefaultKeyMap with custom keymap
	form.WithKeyMap(customizedKeyMap)
	err := form.Run()
	if err != nil {
		return chosen, timeSpent, description, err
	}

	return chosen, timeSpent, description, nil
}

func InputTimeSpentForm(issue Issue, timeSpent, description string) (string, string, error) {
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Log time").
				Description(fmt.Sprintf("%s %s", issue.Key, issue.Fields.Summary)).
				Placeholder("1h / 1h30m / 30m").
				Value(&timeSpent).
				Validate(func(input string) error {
					match := timeSpentValidationRegex.MatchString(input)
					if !match {
						return errors.New("invalid timeSpent format - try 1h / 1h30m / 30m")
					}
					return nil
				}),
			newDescriptionInput(&description),
		),
	)
	form.WithTheme(huh.ThemeDracula())
	err := form.Run()
	if err != nil {
		return timeSpent, description, err
	}

	return timeSpent, description, nil
}
