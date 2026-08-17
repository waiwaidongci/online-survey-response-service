Bug: 创建单选题时，保存的选项列表和调用方传入的切片共享底层数组；调用方后续修改选项会污染已保存题目。

触发方式:

```bash
go test ./internal/service -run TestCreateQuestionKeepsCallerOptionsIndependent -count=20
```

错误信息:

```text
caller mutation leaked into stored options: []string{"green", " blue "}
```
