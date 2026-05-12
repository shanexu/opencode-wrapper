# opencode-wrapper

A wrapper around the [opencode](https://opencode.ai) CLI tool that provides more flexible plugin and settings configuration.

## Install

```bash
# From GitHub
go install github.com/shanexu/opencode-wrapper/cmd/opencodew@latest

# From local source
git clone https://github.com/shanexu/opencode-wrapper.git
cd opencode-wrapper
go install ./cmd/opencodew
```

## Build

```bash
go build -o bin/opencodew ./cmd/opencodew
```

## Usage

```bash
opencodew [options] [-- opencode args]

Wrapper options (must appear before any subcommand):
  --omo <profile>         Select oh-my-openagent config profile
  --omo-slim <profile>    Select oh-my-opencode-slim preset
  --plugin <name>         Set plugin list in opencode.json (can be repeated)
                           Aliases: omo, omo-slim/omos
  --no-plugin             Remove all plugins from opencode.json
  --debug                 Print detected project root and wait for Enter
  --allow-home-root       Allow home directory as project root
  --port <port>           Pass explicit port to opencode (auto-allocated if omitted)
  --editor <editor>       Set EDITOR environment variable for opencode
  --wrapper-help          Show wrapper help

All other arguments (including --help) are passed through to opencode.

Examples:
  opencodew --omo work run "fix bug"          # wrapper consumes --omo, passes rest
  opencodew run --debug                        # all args passed to opencode
  opencodew --plugin omo --plugin foo run      # update plugins then run
  opencodew --no-plugin run                    # clear all plugins then run
  opencodew --editor vim run                   # opencode launches with EDITOR=vim
```

## Project Structure

```
cmd/opencodew/             Entry point
internal/wrapper/
  config.go               Argument parsing (prefix-only, subcommand passthrough)
  config_test.go           ParseArgs unit tests
  root.go                 Project root detection (3-tier fallback)
  omo.go                  OMO config symlink management
  plugin.go               Plugin config update (JSONC, atomic write, aliases)
  port.go                 Free port allocation
  util.go                 Shared utilities
```
