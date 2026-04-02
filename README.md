# Cybernetica DevOps Junior Intern Task - 2026

This project is a production-ready Go service developed for the Cybernetica internship test assignment.

## Features
- **Configuration**: Managed via environment variables (`PORT`, `RESPONSE_MESSAGE`, `ALLOW_ORIGIN`).
- **Endpoints**: 
  - `GET /`: Returns the configured message.
  - `GET /health`: Liveness check (returns `ok`).
  - `GET /ready`: Readiness check (returns `ready`).
- **Observability**: Every request is logged with method, path, status code, and duration.
- **Resilience**: Implements Graceful Shutdown (handles `SIGINT` and `SIGTERM`).
- **Security**: Docker image uses a multi-stage build and runs as a non-root user.

## How to Build and Run
### Using Docker (Recommended)
1. Build the image:
   ```bash
   docker build -t cyber-service .

2. Run the container:
    ```bash
    docker run -p 8000:8000 -e RESPONSE_MESSAGE="Hello Cybernetica!" cyber-service

### Running locally
Ensure you have Go 1.19+ installed:
    ```bash
    go run main.go

## Testing endpoints
Once the service is running, you can verify it using curl:
1. Main Endpoint:
    ```bash
    curl -i http://localhost:8000/

2. Health Check:
    ```bash
    curl -i http://localhost:8000/health

3. Ready Check:
    ```bash
    curl -i http://localhost:8000/ready

## AI Disclosure & Verification

### Tools Used
- **AI Model**: Gemini 3 Flash.

### Manual Contributions & Honesty Statement
- **Learning Curve**: I have no prior experience with the Go programming language. I used AI as a "pair programmer" to translate the logic requirements into working Go code and to understand the language's syntax and strict rules (like unused imports).
- **Graceful Shutdown**: I prompted the AI to explain and implement a clean exit strategy using `context` and `os/signal` to meet the "production-ready" requirement.
- **Dockerization**: Since I am new to DevOps tools, I used AI to build a multi-stage Dockerfile that ensures a small footprint and follows security best practices (non-root user).
- **Troubleshooting**: I faced several "command not found" and "credential helper" errors with Docker on my macOS. I manually identified the binary paths and updated my `.zshrc` file to fix the environment.

### Verification
Despite being new to Go, I verified the solution by:
- Running the service locally with `go run main.go`.
- Building and running the Docker container with custom environment variables.
- Testing all endpoints (`/`, `/health`, `/ready`) using `curl` and verifying that the logs in the terminal show the correct method, status code, and duration.
- Testing the Graceful Shutdown by sending a `SIGINT` (Ctrl+C) and confirming the "Server exited cleanly" message.