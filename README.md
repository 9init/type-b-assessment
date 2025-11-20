# Simple HTTP API - Hello World Service

## Overview

This service implements a single HTTP endpoint that greets users based on the first letter of their name. Names starting with A-M receive a greeting, while names starting with N-Z are rejected.

## Requirements

- Go 1.18 or later (tested with Go 1.23.4)
- No external dependencies (uses only Go standard library)

## How to Run

### Build and Run

```bash
# Build the application
go build -o api ./cmd/api

# Run the executable
./api
```

### Run Directly

```bash
# Run without building
make run
```

The server will start on port 8080 by default. You can change the port by setting the `PORT` environment variable:

```bash
PORT=3000 make run
```

## How to Test

### Run All Tests

```bash
# Run all tests
make test

# Run with verbose output
make test-verbose

# Run with coverage
make test-coverage
```

## API Usage

### Endpoint

```
GET /hello-world?name={name}
```

### Examples

**Valid Request (A-M):**
```bash
curl "http://localhost:8080/hello-world?name=Alice"
# Response: 200 OK
# {"message":"Hello Alice"}
```

**Invalid Request (N-Z):**
```bash
curl "http://localhost:8080/hello-world?name=Zane"
# Response: 400 Bad Request
# {"error":"Invalid Input"}
```

**Missing Parameter:**
```bash
curl "http://localhost:8080/hello-world"
# Response: 400 Bad Request
# {"error":"Invalid Input"}
```

**Empty Parameter:**
```bash
curl "http://localhost:8080/hello-world?name="
# Response: 400 Bad Request
# {"error":"Invalid Input"}
```