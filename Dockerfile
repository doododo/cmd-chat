# 使用官方Go镜像作为构建环境
FROM docker.io/golang:1.21-alpine AS builder

# 设置Go环境变量
ENV GO111MODULE=on
ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOPROXY=https://goproxy.cn,direct

# 设置工作目录
WORKDIR /app

# 复制go mod和sum文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 构建应用
RUN go build -o bin/server ./cmd/server

# 使用更小的基础镜像
FROM docker.io/alpine:latest

# 安装ca-certificates以支持HTTPS请求
RUN apk --no-cache add ca-certificates

# 创建非root用户
RUN adduser -D -s /bin/sh appuser

# 设置工作目录
WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=builder /app/bin/server ./server

# 创建必要的目录
RUN mkdir -p configs logs

# 更改文件所有者
RUN chown -R appuser:appuser ./server ./configs ./logs

# 切换到非root用户
USER appuser

# 暴露端口
EXPOSE 8080

# 启动应用
CMD ["./server"]