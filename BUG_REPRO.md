# Bug 复现说明

## Bug 是什么

`Do` 在两次拨号尝试之间的等待期间不响应 context 取消。第一次拨号失败后进入间隔等待，此时调用 `cancel`，`Do` 仍把剩余等待时间耗完才返回（甚至继续后续尝试），调用方被卡住。期望尽快返回，且 `errors.Is(err, context.Canceled)` 为真。

## 如何触发

```bash
go test ./internal/retry/ -run TestDoRespectsCancelDuringBackoff -count=1 -v
# 或本轨迹新建回归：
go test ./internal/retry/ -run TestDoCancelDuringBackoffReturnsPromptly -count=1 -v
```

## 错误信息（修前）

```
--- FAIL: TestDoRespectsCancelDuringBackoff (0.50s)
    retry_test.go:43: Do did not return after cancel
--- FAIL: TestDoCancelDuringBackoffReturnsPromptly (3.02s)
    cancel_backoff_test.go:58: Do did not return within 3s after cancel
FAIL
```

修好后上述用例应 PASS，`go test ./... -count=1` 全绿。
