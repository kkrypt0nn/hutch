# `hutch`

[![CI Badge](https://img.shields.io/github/actions/workflow/status/kkrypt0nn/hutch/ci.yaml?label=CI)](https://github.com/kkrypt0nn/hutch/actions)
[![Last Commit Badge](https://img.shields.io/github/last-commit/kkrypt0nn/hutch)](https://github.com/kkrypt0nn/hutch/commits/main)
[![Conventional Commits Badge](https://img.shields.io/badge/Conventional%20Commits-1.0.0-%23FE5196?logo=conventionalcommits&logoColor=white)](https://conventionalcommits.org/en/v1.0.0/)

### 🐇 Your lightweight RabbitMQ companion

**Hutch** is a terminal user interface (TUI) for interacting with RabbitMQ clusters, inspired by tools like [K9s](https://k9scli.io/). It provides a lightweight, keyboard-driven interface to explore and manage RabbitMQ directly from your terminal.

## Features

- Interact with RabbitMQ directly from your terminal
- Connect to and switch between multiple clusters
- Configure a default cluster
- Support environment variables for credentials
- Simple YAML-based configuration

## Getting Started

### Installation

#### Pre-built binaries

Pre-built binaries are available via [GitHub Releases](https://github.com/kkrypt0nn/hutch/releases). Download the appropriate archive for your platform, extract it, and place the `hutch` binary in one of the directories in your `PATH`.

## Configuration

Hutch automatically creates a configuration file if one does not already exist.

The configuration file is located at:

| Platform | Path                                              |
| -------- | ------------------------------------------------- |
| Linux    | `~/.config/hutch/config.yaml`                     |
| macOS    | `~/Library/Application Support/hutch/config.yaml` |
| Windows  | `%AppData%\hutch\config.yaml`                     |

These locations are based on Go's `os.UserConfigDir()`.

### Example

```yaml
default: local

clusters:
  - name: local
    url: http://localhost:15672
    username: guest
    passwordEnv: HUTCH_LOCAL_PASSWORD

  - name: production
    url: https://rabbitmq.example.com
    usernameEnv: HUTCH_PRODUCTION_USERNAME
    passwordEnv: HUTCH_PRODUCTION_PASSWORD
```

### Configuration Options

| Field         | Description                                        |
| ------------- | -------------------------------------------------- |
| `default`     | Name of the cluster to use when none is specified. |
| `clusters`    | List of configured RabbitMQ clusters.              |
| `name`        | Name used to identify a cluster.                   |
| `url`         | RabbitMQ management API URL.                       |
| `username`    | Username used for authentication.                  |
| `usernameEnv` | Environment variable containing the username.      |
| `password`    | Password used for authentication.                  |
| `passwordEnv` | Environment variable containing the password.      |

Environment variable fields take precedence over their corresponding static values when configured. If a referenced environment variable is not set, Hutch returns an error.

### Default Configuration

When the configuration file is first created, Hutch initializes it with the following defaults:

- Default cluster: `local`
- URL: `http://localhost:15672`
- Username: `guest`
- Password: Read from `HUTCH_LOCAL_PASSWORD`

## Contributing

Contributions are welcome!

- [Contributing Guidelines](./CONTRIBUTING.md)
- [Code of Conduct](./CODE_OF_CONDUCT.md)

## License

This tool was made with 💜 by Krypton and is under the [MIT License](./LICENSE.md).
