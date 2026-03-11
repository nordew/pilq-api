FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/api ./cmd/api

FROM alpine:3.21 AS runner

RUN apk --no-cache add ca-certificates tzdata \
    && addgroup -S app && adduser -S app -G app

COPY --from=builder /bin/api /bin/api
COPY migrations /migrations

USER app

EXPOSE 3000

ENTRYPOINT ["/bin/api"]
