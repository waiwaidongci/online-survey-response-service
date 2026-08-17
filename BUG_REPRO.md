Bug: 请求上下文取消后，创建问卷的链路仍然使用新的后台上下文，客户端已取消却会收到成功结果。

触发方式:

```bash
go test ./internal/service -run TestCreateSurveyPropagatesContextCanceled -count=20
```

错误信息:

```text
expected context.Canceled, got <nil>
```
