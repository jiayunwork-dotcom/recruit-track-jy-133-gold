FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY . .

RUN GOPROXY=https://goproxy.cn,direct GONOSUMCHECK=* GOTOOLCHAIN=auto go mod tidy
RUN GOTOOLCHAIN=auto CGO_ENABLED=0 GOOS=linux go build -o main .

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/main .
COPY --from=builder /app/sql ./sql

EXPOSE 8080

CMD ["./main"]
