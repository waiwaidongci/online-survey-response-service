Bug: 统计结果中的选项计数字段在部分路径下为 nil，后续写入会触发 panic。

触发方式:

```bash
go test ./internal/service -run TestStatsOptionCountsAreInitialized -count=20
```

错误信息:

```text
single-choice option counts should not be nil
```
