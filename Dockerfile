FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /skyblock-daily-api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=builder /skyblock-daily-api /skyblock-daily-api

USER nonroot:nonroot

EXPOSE 8080

ENTRYPOINT ["/skyblock-daily-api"]
