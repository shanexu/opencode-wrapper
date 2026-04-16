# opencode-wrapper

A wrapper around the [opencode](https://opencode.ai) CLI tool that provides more flexible plugin and settings configuration.

## Build

```bash
go build -o bin/opencode-wrapper ./cmd/opencode-wrapper
```

## Usage

```bash
opencode-wrapper [options] [-- opencode args]

Options:
  --omo <profile>         Select oh-my-openagent config profile
  --debug                 Print detected project root and wait for Enter
  --allow-home-root       Allow home directory as project root
  --port <port>           Pass explicit port to opencode (auto-allocated if omitted)
```

## Project Structure

```
cmd/opencode-wrapper/     Entry point
internal/wrapper/
  config.go               Argument parsing
  root.go                 Project root detection (3-tier fallback)
  omo.go                  OMO config symlink management
  port.go                 Free port allocation
  util.go                 Shared utilities
```
