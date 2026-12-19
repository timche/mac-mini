#!/bin/bash

# portless's proxy daemon, installed the way portless's own docs describe: `sudo
# portless service install`, run again whenever the node or the portless it runs
# should change. Port 443 on 127.0.0.1 is root's on macOS and a session has no
# terminal to sudo from, so without the daemon the first dev server a session starts
# fails outright.
#
# The daemon's plist names the absolute paths of the node and the portless cli.js
# that installed it, both under mise's versioned install directories. A `mise up`
# leaves the old versions on disk, so the daemon keeps working on them; it goes down
# only when one of those two files is deleted, and it picks up a new portless only
# when this runs.
#
# Run as the account, and by Tim: it asks for sudo only when there is something to
# change, and where sudo would ask with no terminal to type at it says what it
# skipped and exits non-zero. machine.sh runs it after root-helper.sh; on a fresh Mac
# that is before install.sh has given mise a node and a portless, so it skips itself
# there and install.sh says to run it.
#
# Safe to re-run: a daemon already on the current node and portless, serving the
# TLDs .zshenv exports and answering on 443, is left alone without sudo.

set -euo pipefail

if [ "$(uname -s)" != Darwin ]; then
  echo "portless.sh is macOS only" >&2
  exit 1
fi

if [ "$(id -u)" -eq 0 ]; then
  echo "portless.sh runs as the account whose dev servers the proxy serves, not as" >&2
  echo "root: the node and portless it installs are that account's mise's. It sudos" >&2
  echo "the install itself." >&2
  exit 1
fi

dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
plist=/Library/LaunchDaemons/sh.portless.proxy.plist
label=sh.portless.proxy

# mise's own install rather than whichever mise is on PATH, the way install.sh asks
# for it: machine.sh's PATH can predate .zshenv being linked.
mise="$HOME/.local/bin/mise"
[ -x "$mise" ] || mise="$(command -v mise 2>/dev/null || true)"

# From $HOME, so the answer is the global config's and not whatever directory this
# was started from. The last line, so a warning mise prints does not become a path.
node=""
where=""
if [ -n "$mise" ]; then
  node="$(cd "$HOME" && "$mise" which node 2>/dev/null | tail -n 1 || true)"
  where="$(cd "$HOME" && "$mise" where npm:portless 2>/dev/null | tail -n 1 || true)"
fi

# The file the package's own bin names, rather than what `mise which portless`
# answers: that is mise's shim, or under its aube installs a shell script in .bin,
# neither of which node can run, and a shim run as root resolves against root's mise.
cli=""
if [ -x "$node" ] && [ -f "$where/node_modules/portless/package.json" ]; then
  # shellcheck disable=SC2016 # node's template literal, not a shell expansion
  cli="$("$node" -e '
    const dir = process.argv[1], pkg = require(`${dir}/package.json`);
    const bin = typeof pkg.bin === "string" ? pkg.bin : pkg.bin && pkg.bin.portless;
    if (bin) console.log(require("path").resolve(dir, bin));
  ' "$where/node_modules/portless" 2>/dev/null || true)"
fi

if [ ! -x "$node" ] || [ -z "$cli" ] || [ ! -f "$cli" ]; then
  echo "Skipped portless's proxy daemon: mise has no node and portless to run it" >&2
  echo "on yet. install.sh installs both; run $dir/portless.sh after it." >&2
  exit 1
fi

# From zsh, because .zshenv is where the list is and every client reads it there;
# the daemon serves what it was installed with, so a list of its own here would take
# a dev URL off the Mac.
# shellcheck disable=SC2016 # zsh expands it, not this shell
tlds="$(zsh -c 'print -r -- $PORTLESS_TLD' 2>/dev/null || true)"
if [ -z "$tlds" ]; then
  echo "PORTLESS_TLD is not set in ~/.zshenv, so there is no list of TLDs to serve." >&2
  echo "install.sh links it; run $dir/portless.sh after it." >&2
  exit 1
fi

# Empty for a plist that is not there or a key it does not have, which reads as
# needing an install either way.
plist_value() {
  plutil -extract "$1" raw "$plist" 2>/dev/null || true
}

# The proxy answers with something, a 404 for a name with no route, whenever it is
# up; curl prints 000 when nothing answered. -k because whether the CA is trusted is
# install.sh's question, not this one.
answers() {
  local code
  code="$(curl -sk -o /dev/null -w '%{http_code}' --max-time 5 https://localhost/ 2>/dev/null || true)"
  [ -n "$code" ] && [ "$code" != 000 ]
}

# launchd prints the job's own pid one tab in, and further `pid =` lines in nested
# sections below it; the first is the job's.
daemon_command() {
  local pid
  pid="$(launchctl print "system/$label" 2>/dev/null |
    sed -n '/^[[:space:]]*pid = /{s/.*= *//;p;q;}')"
  [ -n "$pid" ] && ps -o command= -p "$pid" 2>/dev/null
}

# The version directory each path sits under: node/<version>/bin/node, and
# npm-portless/<version>~aube~<hash>/node_modules/portless/dist/cli.js.
node_version() {
  local path="${1%/bin/node}"
  echo "${path##*/}"
}

portless_version() {
  local path="${1%%/node_modules/*}"
  path="${path##*/}"
  echo "${path%%~*}"
}

was_node="$(plist_value ProgramArguments.0)"
was_cli="$(plist_value ProgramArguments.1)"
was_tlds="$(plist_value EnvironmentVariables.PORTLESS_TLD)"

if [ "$was_node" = "$node" ] && [ "$was_cli" = "$cli" ] && [ "$was_tlds" = "$tlds" ] && answers; then
  echo "portless's proxy daemon is already on node $(node_version "$node") and" \
       "portless $(portless_version "$cli"), serving $tlds"
  exit 0
fi

if [ -z "$was_node" ]; then
  reason="portless's proxy is not installed as a daemon"
elif [ "$was_node" != "$node" ] || [ "$was_cli" != "$cli" ]; then
  reason="the daemon runs node $(node_version "$was_node") and portless $(portless_version "$was_cli"), and mise has node $(node_version "$node") and portless $(portless_version "$cli")"
elif [ "$was_tlds" != "$tlds" ]; then
  reason="the daemon serves ${was_tlds:-no TLDs it recorded} and ~/.zshenv exports $tlds"
else
  reason="the daemon names the current node and portless and nothing answers on https://localhost"
fi

args=()
IFS=, read -r -a tld_list <<<"$tlds"
for tld in "${tld_list[@]}"; do
  args+=(--tld "$tld")
done

# Where sudo would ask with nobody to answer, an unattended provision would hang on
# the prompt; a passwordless or cached sudo goes ahead without a terminal.
if ! sudo -n true 2>/dev/null && [ ! -t 0 ]; then
  echo "Skipped reinstalling portless's proxy daemon, because sudo wants a password" >&2
  echo "and there is no terminal to type it at: $reason." >&2
  echo "Run $dir/portless.sh from a terminal." >&2
  exit 1
fi

echo "$reason; installing it again"

# node and the CLI file by path, so what root runs is the account's and not whatever
# `sudo portless` would find on root's PATH. HOME is the account's, since portless
# keeps its state, its CA and its routes under it and the clients read them there.
sudo env HOME="$HOME" "$node" "$cli" service install "${args[@]}"

now_node="$(plist_value ProgramArguments.0)"
now_cli="$(plist_value ProgramArguments.1)"

if [ "$now_node" != "$node" ] || [ "$now_cli" != "$cli" ]; then
  echo "portless installed its daemon, but the plist names ${now_node:-no node} and" >&2
  echo "${now_cli:-no cli.js} rather than $node and $cli." >&2
  exit 1
fi

# launchd starts the job on its own schedule after the install returns, so the
# process and the answer on 443 are waited for rather than read once.
running=""
waited=0
while [ "$waited" -lt 20 ]; do
  running="$(daemon_command || true)"
  case "$running" in
    "$node $cli "*) answers && break ;;
  esac
  sleep 0.5
  waited=$((waited + 1))
done

case "$running" in
  "$node $cli "*) ;;
  *)
    echo "the daemon's plist is right, but launchd is running ${running:-nothing} for" >&2
    echo "$label rather than $node $cli." >&2
    exit 1
    ;;
esac

if ! answers; then
  echo "the daemon runs $node $cli, but nothing answers on https://localhost." >&2
  echo "Its log is ~/.portless/service.log." >&2
  exit 1
fi

moved=""
if [ -n "$was_node" ] && [ "$was_node" != "$node" ]; then
  moved="node $(node_version "$was_node") → $(node_version "$node")"
fi
if [ -n "$was_cli" ] && [ "$was_cli" != "$cli" ]; then
  moved="${moved:+$moved, }portless $(portless_version "$was_cli") → $(portless_version "$cli")"
fi

echo "portless's proxy daemon runs node $(node_version "$node") and portless" \
     "$(portless_version "$cli"), serving $tlds${moved:+ ($moved)}"
