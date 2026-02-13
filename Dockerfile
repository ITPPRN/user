# Stage 1: Build Go binary
FROM golang:1.25.4-alpine3.22 AS builder

# ติดตั้ง git สำหรับ go mod download
RUN apk add --no-cache git

WORKDIR /app

# copy go.mod/go.sum มาก่อนเพื่อใช้ layer cache
COPY go.mod go.sum ./
RUN go mod download

# copy source ทั้งหมด
COPY . .

# build binary แบบ static
ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64
RUN go build -o main -ldflags="-s -w" ./app/main.go

# Stage 2: Run (Alpine runtime)
FROM alpine:3.22

# ติดตั้ง cert และ timezone
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app
COPY --from=builder /app/main .


EXPOSE 80

ENTRYPOINT ["./main"]
