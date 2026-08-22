# edgecache

edgecache 是一个自建 CDN 边缘缓存节点，负责请求的缓存键规范化、命中/回源判定、
版本化 purge、按 key 回源锁、stale-while-revalidate、容量逐出与命中统计，并
提供一个确定性的命令行演示入口。

## 构建

amd64 / arm64 构建命令：

```bash
./build_benzhi_docker.sh edgecache linux/amd64
./build_benzhi_docker.sh edgecache linux/arm64
```

## 运行

```bash
go run ./cmd/edgecache -budget 1048576
```

## 容器内验证

```bash
go build -mod=vendor ./...
go test -mod=vendor ./...
go vet -mod=vendor ./...
go run ./cmd/edgecache -budget 1048576
```

## 功能

- 缓存键规范化（query 参数排序、主机名小写、指纹）
- 命中判定与 stale 后台刷新（ETag 条件请求）
- 版本化批量 purge（原子失效）
- 按 key 回源锁（超时释放、等待合并）
- 容量预算与逐出（TTL 排序）
- 命中率与回源统计
