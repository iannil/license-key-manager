# Build stage
FROM golang:1.22-alpine AS builder

# 安装编译依赖
RUN apk add --no-cache gcc musl-dev

WORKDIR /app

# 复制依赖文件
COPY go.mod go.sum ./
RUN go mod download

# 复制源码
COPY . .

# 编译
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o /app/license-manager ./cmd/server

# Runtime stage
FROM alpine:3.19

# 安装运行时依赖
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# 创建数据目录
RUN mkdir -p /app/data

# 复制二进制文件
COPY --from=builder /app/license-manager /app/license-manager

# 设置权限
RUN chmod +x /app/license-manager

# 暴露端口
EXPOSE 8080

# 数据卷
VOLUME ["/app/data"]

# 启动命令
CMD ["/app/license-manager"]
