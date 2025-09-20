# Netdata Translator

A lightweight webhook service that receives Netdata alerts and forwards them to Pushover for mobile notifications.

## Overview

This Go-based service acts as a bridge between Netdata monitoring alerts and Pushover notifications, allowing you to receive real-time monitoring alerts on your mobile devices. It provides webhook endpoint validation, alert processing, and secure message delivery.

## Features

- **Webhook Verification**: Supports challenge-response token verification for secure webhook setup
- **Alert Processing**: Converts Netdata alert payloads into formatted Pushover messages
- **Priority Mapping**: Automatically sets high priority for critical alerts
- **Health Check**: Built-in health endpoint for monitoring service status
- **Docker Support**: Containerized deployment with minimal attack surface
- **Security**: Runs as non-root user in scratch container

## Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `PUSHOVER_TOKEN` | Yes | Your Pushover application token |
| `PUSHOVER_USER` | Yes | Your Pushover user/group key |
| `CHALLENGE_SECRET` | No | Secret for webhook verification (recommended) |
| `PORT` | No | Server port (default: 8080) |

## Quick Start

### Using Docker

1. Build the image:
```bash
docker build -t netdata-translator .
```

2. Run the container:
```bash
docker run -d \
  -p 8080:8080 \
  -e PUSHOVER_TOKEN=your_token \
  -e PUSHOVER_USER=your_user_key \
  -e CHALLENGE_SECRET=your_secret \
  netdata-translator
```

### Using Go

1. Install dependencies:
```bash
go mod download
```

2. Set environment variables:
```bash
export PUSHOVER_TOKEN=your_token
export PUSHOVER_USER=your_user_key
export CHALLENGE_SECRET=your_secret
```

3. Run the service:
```bash
go run main.go
```

## API Endpoints

### POST /webhook
Receives Netdata alert webhooks and forwards them to Pushover.

**Challenge Verification**:
- `GET /webhook?crc_token=TOKEN` - Returns HMAC-SHA256 challenge response

**Alert Processing**:
- Accepts JSON payload matching Netdata alert format
- Maps alert severity to Pushover priority (critical → high priority)
- Formats message with chart, severity, duration, and additional info

### GET /health
Health check endpoint returning 200 OK when service is running.

## Alert Format

The service expects Netdata alerts in the following JSON format:

```json
{
  "message": "CPU usage is above 90% for the last 5 minutes",
  "alert": "cpu_usage",
  "info": "System CPU usage has exceeded the warning threshold",
  "chart": "system.cpu",
  "severity": "critical",
  "date": "2025-09-20T14:30:45.123Z",
  "duration": "5m 30s"
}
```

## Pushover Message Format

Alerts are formatted as structured messages:

```
Title: Netdata Alert: cpu_usage

Chart: system.cpu
Severity: critical
Duration: 5m 30s

CPU usage is above 90% for the last 5 minutes

Info: System CPU usage has exceeded the warning threshold
Space: production
```

## Configuration

### Pushover Setup

1. Create a Pushover application at https://pushover.net/apps
2. Note your application token and user key
3. Configure the environment variables

### Building

```bash
go build -o netdata-translator .
```

### Testing

Use the included test payload:

```bash
curl -X POST http://localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -d @test-alert-payload.json
```