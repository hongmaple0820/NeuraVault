FROM golang:1.21-alpine AS builder

WORKDIR /app

# 安装依赖
RUN apk add --no-cache git gcc musl-dev

# 复制 go.mod 和 go.sum
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 构建应用
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -a -installsuffix cgo -o main cmd/main.go

# 最终镜像
FROM alpine:3.18

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# 从构建镜像复制二进制文件
COPY --from=builder /app/main .
COPY --from=builder /app/config/config.yaml ./config/ 2>/dev/null || true

EXPOSE 8080

CMD ["./main"]
