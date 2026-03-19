FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o bin/paycalc ./cmd/server
RUN go build -o bin/paycalc-cli ./cmd/cli

FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/bin/paycalc /app/paycalc
COPY --from=builder /app/bin/paycalc-cli /app/paycalc-cli
COPY --from=builder /app/migrations /app/migrations

ENV DB_PATH=/app/data/paycalc.db
ENV JWT_SECRET=change-me-in-production
ENV PORT=8080

RUN mkdir -p /app/data

EXPOSE 8080

CMD ["/app/paycalc"]
