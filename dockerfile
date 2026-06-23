FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o notas-api main.go

FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/notas-api .

RUN adduser -D appuser

USER appuser

EXPOSE 8080

CMD ["./notas-api"]