# dialretry

带间隔等待的拨号重试工具：调用方传入 context、最大次数和两次尝试之间的等待时间，失败则再试。

## 构建 / 测试

```bash
go build ./...
go test ./... -count=1
go run ./cmd/retrydemo
```

## 本题

含 Bug 的修前树：第一次拨号失败后进入间隔等待，此时取消 context，`Do` 不能及时返回。详见 `BUG_REPRO.md`。
