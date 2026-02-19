FROM golang:1.23-alpine AS base

RUN apk add --no-cache git curl netcat-openbsd

# Install Air for hot-reload (GOTOOLCHAIN=auto lets Go fetch the right version)
ENV GOTOOLCHAIN=auto
RUN go install github.com/air-verse/air@latest

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN go mod tidy

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

EXPOSE 8080

CMD ["/entrypoint.sh"]
