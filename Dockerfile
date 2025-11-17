FROM golang:1.24-alpine

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o main ./cmd/api

RUN echo "=== Current directory ===" && \
    pwd && \
    echo "=== Files in current dir ===" && \
    ls -la && \
    echo "=== Main file path ===" && \
    find / -name "main" -type f 2>/dev/null

EXPOSE 8080

CMD ["/api/main"]