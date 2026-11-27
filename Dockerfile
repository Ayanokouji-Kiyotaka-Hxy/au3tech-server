# ! ----- 1. 构建静态资源 -----
FROM node:22-alpine AS builder
WORKDIR /app

# 复制依赖清单，利用 docker 层缓存
COPY package*.json ./
RUN npm install

# 复制源码并构建
COPY . .
RUN npm run build

# ! ----- 2. Nginx 运行时 -----
FROM nginx:stable-alpine

# 时区
RUN apk --no-cache add tzdata && \
    cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    echo "Asia/Shanghai" > /etc/timezone

# 自定义 Nginx 配置
COPY nginx.conf /etc/nginx/conf.d/default.conf

# 复制构建产物
COPY --from=builder /app/dist /usr/share/nginx/html

EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
