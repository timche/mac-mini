# Every Homebrew package this Mac has, applied with `brew bundle --no-upgrade` —
# by bootstrap-system.sh in the machine phase, and again by install.sh once the
# account is being built. One declarative list for both.
#
# --no-upgrade, so a re-run installs what is missing and moves no version. That
# matters more here than on a box you throw away: this Mac is reached over the
# very sshd and tailnet a run touches. `brew bundle upgrade` moves them when that
# is what is wanted.
#
# mise carries language runtimes and the npm packages that run on the node it
# provides; everything else a CLI is belongs here.
#
# xcodes and aria2 are deliberately not here. Both exist only for the Xcode
# download, which is xcode.sh's and happens only where there is a terminal to type
# an Apple ID at — so declaring them would install two packages on every
# unattended provision for a step it is never going to run, and would turn aria2's
# absence from a slower download into a failed dependency.

# gh clones with the token it holds, and git's credential helper shells out to it
# for every push made here; op reads the signing key and the signing certificates
# out of 1Password; jq patches a config in docker.sh and in install.sh. btop is the
# one that is only for whoever logs in to look at the machine.
brew "btop"
brew "gh"
brew "jq"

# The formula, not the cask of nearly the same name: the cask is the standalone
# app, and an app is a login item inside a GUI session, where tailscale.sh makes
# this a root system daemon that is up before anybody logs in.
#
# This one is the exception to `brew bundle upgrade` being the whole of an
# upgrade: root is running the tailscaled it exec'd at the last daemon start, so
# an upgraded formula reaches it only through `sudo brew services restart
# tailscale`, from the LAN, since that drops every tailnet connection.
brew "tailscale"

# docker on a Mac is a Linux VM and a CLI pointed into it, and OrbStack is both:
# the VM, the docker CLI, compose and buildx all come out of the one app, which is
# why no docker formula is declared beside it. Its memory is dynamic and returns
# to macOS as the VM stops using it, which a Mac running browsers and Electron
# outside the VM needs.
cask "orbstack"

# The cask rather than a formula because 1Password ships the CLI itself. Nothing
# declares `adopt`: brew bundle passes --adopt to every cask install of its own
# accord, which is what takes over a copy that arrived by another route instead of
# refusing to lay a cask over it.
cask "1password-cli"

# The shell Claude Code's Bash tool runs in, through CLAUDE_CODE_SHELL. /bin/bash
# is 3.2, which lacks the bash 4 a model writes without being told not to; the
# scripts here keep to 3.2 and /bin/bash all the same.
brew "bash"

brew "fd"
brew "ffmpeg"
# Keg-only beside ffmpeg, whose bottle has no libfreetype: drawtext, which labels
# a `window record` clip, is only here.
brew "ffmpeg-full"
brew "glow"
brew "ripgrep"
brew "shellcheck"
brew "starship"
brew "zoxide"

# The click and the keystroke sent to whatever app is in front, which is the one thing
# two sessions cannot both do at once: focus-lock serialises it and claude-hooks' guard
# refuses it outside that lock.
brew "cliclick"

# Runs a Python tool without installing it, the way bunx and npx do on node, and one of
# the runners claude-hooks' guard reads through to find the command underneath.
brew "uv"

# Tim's own rather than any script's: the PlanetScale CLI, for a project whose database
# is there. Nothing here calls it.
brew "pscale"

# The secrets scan mochi runs over a post before sending it, which it takes from
# Homebrew's own path and refuses to post without.
brew "betterleaks"

# The browser Tim uses and Claude in Chrome drives.
cask "google-chrome"

# The virtual machines, Windows on ARM for the Windows half of an Electron app
# among them. UTM rather than Parallels, whose command line is its paid edition's,
# or VMware Fusion, whose download sits behind a Broadcom account Homebrew cannot
# reach; utmctl starts and stops a VM from an SSH session.
cask "utm"
