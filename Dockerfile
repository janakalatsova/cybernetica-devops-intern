# Stage 1: Build
FROM golang:1.19-alpine AS builder
WORKDIR /app
COPY go.mod ./

RUN go mod download
COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /service main.go

# Stage 2: Final
FROM alpine:latest
RUN adduser -D -u 10001 appuser
COPY --from=builder /service /service
USER appuser
EXPOSE 8000
CMD ["/service"]