#!/usr/bin/env bash
# Records the README demos into docs/ against the mock API. Needs Go and Docker.
# The sample worklogs are placed relative to today, so record after the first week of a month
# to get a filled calendar.
set -euo pipefail
cd "$(dirname "$0")/.."

image=ghcr.io/charmbracelet/vhs@sha256:fa3ee7d3a83ff04336b62cb9071ba81ad6a8ef3f55942d15b3d3cc40252b961c # v2.0.1
build=dist/demo
mkdir -p "$build" docs
CGO_ENABLED=0 GOOS=linux go build -o "$build/gojira" .
CGO_ENABLED=0 GOOS=linux go build -o "$build/mockapi" ./demo/mockapi

# The worklogs demo edits the last working day: today, or Friday on weekends.
today=$(date -u +%F)
back=0
case $(date -u +%u) in
  6) back=1 ;;
  7) back=2 ;;
esac
# GNU date, or BSD date on macOS
workday=$(date -u -d "$today - $back day" +%F 2>/dev/null || date -u -v-"${back}"d +%F)
left=""
if [ "$back" -gt 0 ]; then left="Hide\nSleep 2s\nLeft@500ms $back\nSleep 1s\nShow"; fi
# awk, because BSD sed does not turn \n into a newline
awk -v left="$left" '$0 == "#BACK" { print left; next } { print }' demo/worklogs.tape > "$build/worklogs.tape"
cp demo/log.tape "$build/log.tape"

record() { # tape, partially logged day
  # No network: nothing but the mock API is reachable.
  docker run --rm --network none -v "$PWD:/vhs" -w /vhs --entrypoint bash \
    -e GOJIRA_JIRA_INSTANCE_URL=http://127.0.0.1:8099 \
    -e GOJIRA_TEMPO_URL=http://127.0.0.1:8099/tempo \
    -e GOJIRA_HOLIDAYS_URL=http://127.0.0.1:8099/holidays \
    -e LC_TIME=en_US.UTF-8 \
    -e GOJIRA_JIRA_LOGIN=demo@example.com \
    -e GOJIRA_JIRA_TOKEN=demo \
    -e GOJIRA_JIRA_ACCOUNT_ID=demo \
    -e GOJIRA_TEMPO_TOKEN=demo \
    -e OWNER="$(id -u):$(id -g)" \
    "$image" -c '
      export PATH="/vhs/dist/demo:$PATH"
      mockapi -day "$1" & sleep 1
      vhs "dist/demo/$0.tape"
      status=$?
      chown "$OWNER" docs/*.gif docs/*.png
      exit "$status"' "$1" "$2"
}

record worklogs "$workday"
record log "$today"
