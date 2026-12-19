# gojira

Small cli helper for adding/updating work logs in Jira / Tempo.
Based on [urfave/cli](https://github.com/urfave/cli/), [charmbracelet/huh](https://github.com/charmbracelet/huh)
and [rivo/tview](https://github.com/rivo/tview)

Part of [inq.pm](https://inq.pm).

![Adding, editing and deleting work logs in the gojira worklogs screen](docs/worklogs.gif)

Colors in the calendar and the day total show how much time you logged:

- 🟠 **orange**: less than 8h
- 🟢 **green**: exactly 8h
- 🔵 **blue**: overtime, more than 8h
- 🔴 **red**: public holiday (calendar only), not counted as working time
- ⚪ **white**: nothing logged, weekends are grey

The month total uses the same colors, compared to the working hours up to today.
Holidays are fetched for the country in your `LC_TIME`, e.g. `en_US.UTF-8`.

## Features

`gojira`

Argument-less call will try to detect jira issue from git branch name. If detected it will automatically
perform `gojira log ISSUE`, otherwise will display issues from `gojira issues` command.

`gojira issues`

Displays issues you logged time on today and the last 10 updated issues assigned to you. Select one to log
time on it, or to edit the time already logged today.

`gojira worklogs`

Full-screen view of your work logs, with a calendar and the total for the month.

| Key                              | Action                                              |
|----------------------------------|-----------------------------------------------------|
| `←` / `→`                        | previous / next day                                 |
| `Shift` + `←` / `→`              | previous / next month                               |
| `Tab`                            | switch between work logs and latest issues          |
| `Enter`                          | edit the selected work log, or log time on an issue |
| `Delete`                         | delete the selected work log                        |
| `/`                              | search issues                                       |
| `l`                              | show latest issues again                            |
| `r`                              | refresh work logs                                   |
| `Esc`                            | close a form, or exit                               |

`gojira log [-m DESCRIPTION] [ISSUE] [TIME_SPENT]`

Adds or updates existing `ISSUE` work log with given `TIME_SPENT`. If `TIME_SPENT` is not provided you will be prompted
for it.

- `ISSUE` could be straight Issue Key like `TICKET-999`, jira url
  like `https://instance.atlassian.net/browse/TICKET-999`
  or any other string containing single issue key. Uppercase is important!
  Without it, the issue is taken from the git branch name.
- `TIME_SPENT` accepts jira format like `1h30m / 2h 20m`.
- `-m` sets the work log description. It has to come before `ISSUE`.

![Logging time with gojira log and gojira issues](docs/log.gif)

## Installation

Download a binary for Linux or macOS from the [releases page](https://github.com/jzyinq/gojira/releases),
or clone the repository and run `make install`.

## Configuration

`gojira` needs a couple of env variables right now that you have to configure:

- Export below values in your .bashrc / .zshrc / .profile file:

```
export GOJIRA_JIRA_INSTANCE_URL="https://<INSTANCE>.atlassian.net"
export GOJIRA_JIRA_LOGIN="your@email.com"
export GOJIRA_JIRA_TOKEN="generate at https://id.atlassian.com/manage-profile/security/api-tokens"
export GOJIRA_TEMPO_TOKEN="generate at https://<INSTANCE>.atlassian.net/plugins/servlet/ac/io.tempo.jira/tempo-app#!/configuration/api-integration"
```  

- Now we need to fetch one last env variable using previously saved values:

`export GOJIRA_JIRA_ACCOUNT_ID=` - fetch it using this curl:

```bash 
curl --request GET \
  --url "$GOJIRA_JIRA_INSTANCE_URL/rest/api/3/user/bulk/migration?username=$GOJIRA_JIRA_LOGIN" \
  --header "Authorization: Basic $(echo -n $GOJIRA_JIRA_LOGIN:$GOJIRA_JIRA_TOKEN | base64)"
```

If you receive `unknown` as `accountId`, just get it from your jira profile url instead:

```
https://<INSTANCE>.atlassian.net/jira/people/<ACCOUNT_ID>
```

Just remember to urldecode it. Save it and you should ready to go!

### User config file

Optional settings live in `~/.config/gojira/config.yaml` (`$XDG_CONFIG_HOME/gojira/config.yaml` if set).
gojira works without it.

```yaml
# Time logged on these issues is left out of the total in the worklogs summary,
# e.g. for meetings or absences tracked as Jira issues.
excludedIssues:
  - TICKET-123
```

## Development

```bash
make build   # build to dist/gojira
make tests   # run tests with coverage
make fixer   # run golangci-lint
make demo    # record the GIFs in this README (needs docker)
```

Debug logs are written to `/tmp/gojira.log`.

### Trying it without a Jira account

`demo/mockapi` is an in-memory Jira and Tempo API with made-up issues and work logs, also used for the GIFs above.
Start it with `go run ./demo/mockapi`, then in another terminal:

```bash
export GOJIRA_JIRA_INSTANCE_URL=http://127.0.0.1:8099
export GOJIRA_TEMPO_URL=http://127.0.0.1:8099/tempo
export GOJIRA_HOLIDAYS_URL=http://127.0.0.1:8099/holidays
export GOJIRA_JIRA_LOGIN=demo GOJIRA_JIRA_TOKEN=demo GOJIRA_JIRA_ACCOUNT_ID=demo GOJIRA_TEMPO_TOKEN=demo
go run . worklogs
```

## Releasing

1. Tag the commit on `master` with a semver version with a `v` prefix, and push the tag: `git tag v1.2.3 && git push origin v1.2.3`.
2. The release workflow builds Linux and macOS binaries, sets the version shown by `gojira`,
   and publishes a GitHub Release with generated notes.
3. Edit the release description on GitHub to summarize the changes. It is the changelog.

## Changelog

See [releases](https://github.com/jzyinq/gojira/releases).

## License

[MIT](./LICENSE)
