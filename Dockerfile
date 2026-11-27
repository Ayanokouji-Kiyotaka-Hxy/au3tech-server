# ! ----- 构建阶段 -----
FROM golang:1.27-alpine AS builder
WORKDIR /app

# 先复制依赖文件，利用缓存
ENV GOPROXY=https://goproxy.cn,direct
COPY go.mod go.sum ./
RUN go mod download

# 复制源码并编译 (CGO_ENABLED=0 生成静态二进制)
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/server

# ! ----- 运行阶段 -----
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata
ENV TZ=Asia/Shanghai

WORKDIR /app

# 只复制二进制和必要资源
COPY --from=builder /app/server .
RUN mkdir -p uploads && chown -R 1000:1000 uploads

EXPOSE 8080

# 建议非 root 运行
USER 1000:1000

CMD ["./server"]