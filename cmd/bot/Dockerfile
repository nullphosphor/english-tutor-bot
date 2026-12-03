FROM golang:1.27.3-alpine3.24 AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .

RUN CGO_ENABLED=0 GOOS=linux \
    go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/english-tutor-bot \
    ./cmd/bot
FROM alpine:3.24

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -G app app
WORKDIR /app
COPY --from=builder /out/english-tutor-bot /usr/local/bin/english-tutor-bot
USER app:app
ENTRYPOINT ["/usr/local/bin/english-tutor-bot"]
