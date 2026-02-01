# Go HTTP Track

## How to Run Locally

### Prerequisites
- Go 1.21+ installed
- Two terminal windows

### Start Service A (Echo API)
```bash
cd service-a
go run .
```
Service A will start on localhost:8080
![](screenshots/1.png)

### Start Service B (Client) in a new terminal
```bash
cd service-b
go run .
```
Service B will start on localhost:8081
![](screenshots/2.png)

## Testing

### Success Case
With both services running:
```bash
curl "http://127.0.0.1:8081/call-echo?msg=hello"
```
Expected output:
```json
{
  "service_b": "ok",
  "service_a": {
    "echo": "hello"
  }
}
```

![Success Response](screenshots/success.png)

### Failure Case
Stop Service A (Ctrl+C), then run the same curl command:
```bash
curl "http://127.0.0.1:8081/call-echo?msg=hello"
```
Expected output (HTTP 503):
```json
{
  "service_b": "ok",
  "service_a": "unavailable",
  "error": "Get \"http://127.0.0.1:8080/echo?msg=hello\": dial tcp 127.0.0.1:8080: connect: connection refused"
}
```
![Failure Response](screenshots/3png)

![Failure Response](screenshots/failure.png)

## What Makes This Distributed?

This system is distributed because it consists of two independent processes running on the same machine but communicating over the network via HTTP. Service B acts as a client that makes network calls to Service A, demonstrating inter-service communication. The services are loosely coupled - they can be started, stopped, and scaled independently. When Service A fails, Service B handles the error gracefully with timeouts and appropriate error responses, showcasing the challenges of distributed systems like network failures and latency.
