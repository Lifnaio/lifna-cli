# lifna

Command-line tool for [Lifna](https://cloud.lifna.io) managed Drupal hosting. Open a shell, run Drush, pull your database and clone your code from the terminal.

## Install

**Homebrew (macOS, Linux)**

```sh
brew install lifnaio/tap/lifna
```

**Install script (macOS, Linux)**

```sh
curl -fsSL https://raw.githubusercontent.com/Lifnaio/lifna-cli/main/install.sh | sh
```

It checks the download against the release checksums. It installs to `/usr/local/bin` if that's writable, otherwise to `~/.local/bin`. Set `LIFNA_VERSION=v0.1.0` or `LIFNA_INSTALL_DIR=…` to change that.

**Windows:** download `lifna_windows_amd64.zip` from [Releases](https://github.com/Lifnaio/lifna-cli/releases) and put `lifna.exe` on your `PATH`.

## Sign in

```sh
lifna login
```

This prints a short code and opens Lifna in your browser. Approve the code there and the CLI is signed in for 90 days. You can see and sign out computers under **Account settings → Command-line access**. Run `lifna logout` to revoke this computer's token.

## Use

Environments are addressed as `<site>.<environment>`.

```sh
lifna sites                          # your sites and environments
lifna envs acme                      # one site's environments, URLs and git remote

lifna shell acme.main                # interactive shell (alias: lifna ssh)
lifna drush acme.main status         # any Drush command
lifna drush acme.main sql-dump > acme.sql
lifna exec acme.main -- ls web/sites/default

lifna db pull acme.main              # download a database dump
lifna files pull acme.main           # download public files
lifna git clone acme                 # clone the site's GitHub repository
```

`drush` and `exec` attach a terminal when you run them interactively. When output is piped or redirected, stdout and stderr stay separate and byte-exact. Force either mode with `-t` / `-T`. The CLI exits with the remote command's exit code, so it works in scripts.

Opening a shell or running a command needs permission to manage the site. Every session shows in the environment's activity log.

### Scripts and CI

Set `LIFNA_TOKEN` (and `LIFNA_API_URL` for a non-default Lifna) to run without a config file.

## How it works

There's no SSH. The CLI talks to Lifna over HTTPS. Shell and Drush sessions get a one-time, five-minute ticket that names the environment's container, signed by Lifna. They then stream over a WebSocket to the same shell service the browser terminal uses. The token is stored in your OS config directory (`~/.config/lifna/config.json` on Linux, `~/Library/Application Support/lifna/config.json` on macOS) with owner-only permissions.

## Releasing

Push a `v*` tag. GoReleaser builds macOS, Linux and Windows binaries, publishes a GitHub Release and updates the cask in [Lifnaio/homebrew-tap](https://github.com/Lifnaio/homebrew-tap). The workflow needs a `HOMEBREW_TAP_TOKEN` secret: a fine-grained token with *Contents: read and write* on `Lifnaio/homebrew-tap`.
