# gojira

Small cli helper for adding/updating work logs in Jira / Tempo.
Based on [urfave/cli](https://github.com/urfave/cli/), [charmbracelet/huh](https://github.com/charmbracelet/huh)
and [rivo/tview](https://github.com/rivo/tview)

Part of [inq.pm](https://inq.pm).

## Features

`gojira`

Argument-less call will try to detect jira issue from git branch name. If detected it will automatically
perform `gojira log ISSUE`, otherwise will display issues from `gojira issues` command.

`gojira issues`

Displays last 5 jira issues that were recently updated and are assigned to you. Select one to update worklog with
additional time spent.

`gojira worklogs`

Displays today's work logs - select one to edit existing work log.

`gojira log ISSUE [TIME_SPENT]`

Adds or updates existing `ISSUE` work log with given `TIME_SPENT`. Is `TIME_SPENT` is not provided you will be prompted
for it.

- `ISSUE` could be straight Issue Key like `TICKET-999`, jira url
  like `https://instance.atlassian.net/browse/TICKET-999`
  or any other string containing single issue key. Uppercase is important!
- `TIME_SPENT` accepts jira format like `1h30m / 2h 20m`.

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
```

Debug logs are written to `/tmp/gojira.log`.

## Releasing

1. Tag the commit on `master` with a semver version with a `v` prefix, and push the tag: `git tag v1.2.3 && git push origin v1.2.3`.
2. The release workflow builds Linux and macOS binaries, sets the version shown by `gojira`,
   and publishes a GitHub Release with generated notes.
3. Edit the release description on GitHub to summarize the changes. It is the changelog.

## Changelog

See [releases](https://github.com/jzyinq/gojira/releases).

## License

[MIT](./LICENSE)
