# 官方 Go 镜像，自带完整工具链
# 本题 go.mod 为 go 1.22，无外部依赖（无 go.sum）
FROM golang:1.22

WORKDIR /app

# 无外部依赖 / 无 go.sum：直接复制源码
COPY . .

# 预编译一次，把编译缓存留在镜像里（不要在构建期跑会必红的 go test）
RUN go build ./...

CMD ["bash"]
