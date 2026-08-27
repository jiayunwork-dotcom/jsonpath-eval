# jsonpath-eval — Go JSONPath 查询求值与批量匹配 HTTP 服务

给定 JSON 文档与 JSONPath 表达式，求出匹配节点并可做投影、聚合与 RFC 6902 补丁；表达式非法或路径越界时返回错误，不得静默空结果。批量查询须对同一文档给出稳定集合，集合运算与单条求值一致。

## 构建 / 运行 / 测试

```text
go build ./...                        # 编译
go run . -path '$.store.books[*].title' -file bookstore.json   # 运行
go test ./...                         # 测试
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
