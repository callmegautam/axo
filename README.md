# axo

Small tools for everyday terminal annoyances, behind one command.

![demo](docs/demo.gif)

```sh
seq 3
axo last              # the output of seq 3 is now on your clipboard
axo port 3000 --kill  # stop whatever is on port 3000
axo serve photo.jpg   # scan the QR code with your phone
```

## Install

```sh
# Homebrew (macOS, Linux)
brew install callmegautam/tap/axo

# Scoop (Windows)
scoop bucket add callmegautam https://github.com/callmegautam/scoop-bucket
scoop install axo

# Fedora
sudo dnf copr enable callmegautam/axo && sudo dnf install axo

# Linux and macOS script
curl -fsSL https://raw.githubusercontent.com/callmegautam/axo/main/install.sh | sh

# Go
go install github.com/callmegautam/axo@latest
```

On Windows without Scoop: `irm https://raw.githubusercontent.com/callmegautam/axo/main/install.ps1 | iex`

## Set up `last`

`axo last` needs a hook that marks where each command's output starts. Add one line after your prompt is set up:

```sh
eval "$(axo init zsh)"     # .zshrc
eval "$(axo init bash)"    # .bashrc, bash 4.4 or newer
axo init fish | source     # config.fish
```

It reads the output from **tmux** or **kitty** (with `allow_remote_control`, last output only). In any other terminal, run `axo shell` first, which records the session. `axo doctor` says what is missing.

## Tools

| Command | What it does |
|---|---|
| `axo last [n]` | copy earlier output. `-c` adds the command, `--md` a code fence, `--pick` chooses |
| `axo port [n]` | show what is using a port, `--kill` stops it |
| `axo x file` | extract any archive into its own folder |
| `axo clip` | copy from a pipe or file, paste when run alone |
| `axo serve path` | share a file or folder on your network |
| `axo receive` | upload files from your phone |
| `axo qr text` | QR code in the terminal |
| `axo ip` | local, public and Tailscale addresses |
| `axo env` | keys missing from `.env`, never prints values |
| `axo run` | run a package.json script, make target or just recipe |
| `axo clean` | delete `node_modules`, `target` and other build folders |
| `axo size` | what is taking space |
| `axo jwt`, `time`, `uuid`, `secret` | decode, convert and generate |
| `axo b64`, `url`, `hash`, `json` | encode, checksum and format |

Run `axo` alone for a searchable menu. Every command is described in [docs/cli](docs/cli/axo.md).

## Config

`~/.config/axo/config.json` (on macOS `~/Library/Application Support/axo/config.json`):

```json
{
  "aliases": { "p": ["port"] },
  "defaults": { "serve": ["--timeout=30m"] }
}
```

## Good to know

- `last` hides things that look like tokens, keys and passwords. It is a safety net, not a guarantee. `--raw` turns it off.
- `serve` and `receive` use plain HTTP on your network with a random link. Do not use them on networks you do not trust.
- `ip` asks api.ipify.org for your public address, `--no-public` skips it.
- No telemetry.
- Tested on Linux. macOS and Windows builds are compiled but not yet tested, and `last` does not work on native Windows.

## License

[MIT](LICENSE)
