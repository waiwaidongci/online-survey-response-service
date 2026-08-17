Bug: 已发布问卷仍被判定为可编辑状态，标题和题目可以在发布后被继续修改。

触发方式:

```bash
go test ./internal/service -run TestPublishedSurveyCannotBeEdited -count=20
```

错误信息:

```text
expected survey_not_editable, got <nil>
```
