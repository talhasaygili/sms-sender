# SMS Sender

A small Go application that reads pending SMS messages from a PostgreSQL database
and sends them to a webhook endpoint. The service can automatically send messages
every few minutes using a simple scheduler, and also exposes a couple of API
endpoints for controlling the scheduler and listing sent messages.

This is a lightweight demo-style project built to show basic Go structure,
simple scheduling logic, and communication with an external service.

## Tech Stack

- Go 1.22+
- PostgreSQL (via docker-compose)
- Standard Go `net/http`
- webhook.site (used as a fake SMS provider)

## Features

- Fetches messages where `status = 'pending'`
- Sends **max 2 messages at a time**
- Marks messages as:
  - `sent` when webhook returns 202
  - `failed` when an error occurs
- Basic scheduler that runs automatically every X minutes
- API to:
  - start/stop the scheduler
  - view sent messages

## Swagger / OpenAPI

The OpenAPI definition is available in `docs/swagger.yaml`.

You can open it on https://***.swagger.io/
and try the endpoints against `http://localhost:8081`.


## Running the Project

### 1. Start PostgreSQL

From the project root:

```bash
docker-compose up -d
