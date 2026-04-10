# Dead Man's Breadcrumb

A lightweight Go-based heartbeat service designed for service health monitoring and alerting. It provides an HTTP endpoint for services to report their status and a background scheduler that monitors these "breadcrumbs" and sends email alerts if the heartbeats stop.

## Idea

Identify some activities in your daily life that are unique to you and which you regularly do. Figure out if you can call an API whenever those activities happen. 

eg: 
- **Login into PC/laptop**: Call an API when you login using curl. Add it to your systemd(linux), daemond(mac).
- **Thunderbird/Emails check**: Extension to call the API whenever you open thunderbird to check emails.
- **Exercise Routine**: Detect workout or smart watch charge notifications on mobile and trigger the API. Use tasker, IFTT, Bixby routines etc..

Whenever the api is called, a simple dummy file entry is created in a directory. The service checks for latest such entries created/updated. If none are found for x days, the service assumes the worst and triggers an email. 

## Features

- **Heartbeat API**: A simple POST endpoint `/heartbeat` for services to report their caller name.
- **File-Based Storage**: Each caller's status is tracked by an empty file in a configured directory.
- **Background Scheduler**: A periodic check ensures that a minimum number of services have updated their heartbeat recently.
- **SMTP Alerts**: Automatic email notifications when the heartbeat criteria are not met.
- **Environment Configuration**: Easy setup using a `.env` file for all ports, paths, and SMTP settings.

## Prerequisites

- [Go](https://golang.org/dl/) (1.24.2 or higher)

## Installation

1. Clone this repository:
   ```bash
   git clone https://github.com/your-username/deadmans-breadcrumb.git
   cd deadmans-breadcrumb
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

3. Create and configure your `.env` file (see [Configuration](#configuration) below):
   ```bash
   touch .env
   # Edit .env with your favorite editor
   ```

## Building

You can build the project using the provided `Makefile`.

### Local Build
To build the executable for your current operating system and architecture:
```bash
make build
```
The resulting binary will be named `deadmans-breadcrumb`.

### Build for Multiple Platforms
To build binaries for Linux, macOS, and Windows:
```bash
make build-all
```

### Versioning
You can specify a version string during the build:
```bash
make build VERSION=v1.2.3
```

## Configuration

All configuration is handled through a `.env` file. By default, the service looks for a file named `.env` in the current working directory.

### Custom Configuration Path
You can provide a specific path to a configuration file using the `-config` flag:
```bash
./deadmans-breadcrumb -config /path/to/your/.env
```

| Variable | Description | Default |
|----------|-------------|---------|
| `HEARTBEAT_PORT` | Port for the HTTP heartbeat service | `8080` |
| `STORAGE_DIR` | Directory where caller files are stored | `./heartbeats` |
| `CHECK_INTERVAL_SECONDS` | How often the scheduler checks for heartbeats | `3600` |
| `MIN_FILES_COUNT` | Minimum number of recently updated files required | `1` |
| `MAX_AGE_DAYS` | Time window (in days) to consider a file "updated" | `1` |
| `SMTP_HOST` | SMTP server host address | `smtp.gmail.com` |
| `SMTP_PORT` | SMTP server port | `587` |
| `SMTP_USER` | SMTP username for authentication | `(required)` |
| `SMTP_PASS` | SMTP password for authentication | `(required)` |
| `EMAIL_FROM` | Sender email address | `(required)` |
| `EMAIL_TO` | Recipient email address for alerts | `(required)` |
| `EMAIL_SUBJECT` | Subject of the alert email | `Heartbeat Alert` |
| `EMAIL_BODY` | Body of the alert email | `Warning: The minimum number of updated files has not been reached.` |

## Usage

### Running the Service

Using `go run`:
```bash
go run main.go
```

Using the built binary:
```bash
./deadmans-breadcrumb
```

To check the version:
```bash
./deadmans-breadcrumb -version
```

The service will start on the configured `HEARTBEAT_PORT`.

### Sending a Heartbeat

To report a heartbeat, send a `POST` request to `/heartbeat` with the caller's name in the JSON payload:

```bash
curl -X POST http://localhost:8080/heartbeat \
     -H "Content-Type: application/json" \
     -d '{"caller": "my-service"}'
```

### Running Tests

To run the test suite and verify the functionality:

```bash
go test -v .
```

## Releases

This project uses semantic versioning and GitHub Actions for automated releases.

- **Automatic Releases**: Every push to the `main` branch automatically bumps the patch version and creates a new release with pre-built binaries.
- **Manual Releases**: Minor and major releases can be triggered manually via the "Manual Release" workflow in GitHub Actions.

## Security Note

The service includes basic sanitization for caller names to prevent path traversal attacks. However, it is recommended to run this service in a restricted network environment.

## License

This project is open-source and available under the [MIT License](LICENSE).
