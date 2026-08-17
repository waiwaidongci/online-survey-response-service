Bug: 仓库层返回的包装错误没有被服务层正确识别，重复提交等错误会被当成内部错误处理。

触发方式:

```bash
go test ./internal/service -run TestSurveyServiceGetSurveyRecognizesWrappedNotFound -count=20
```

错误信息:

```text
expected wrapped not found error, got get_survey_failed: failed to get survey
```
