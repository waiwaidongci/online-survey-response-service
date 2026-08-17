# 项目：在线问卷系统API

从0做一个Go在线问卷系统API，用Gin和PostgreSQL实现，分为管理员和答题用户。管理员可以创建问卷、维护单选多选填空等题型、设置是否必答、发布和关闭问卷；答题用户可以填写并提交答卷，提交时按题型校验答案；管理员可以查看每份答卷、按选项统计结果、导出原始数据。一份问卷要记录创建时间、发布时间和截止时间。代码按Go企业分层组织：cmd/api/main.go、cmd/migrate、internal/config、internal/model、internal/repository、internal/service、internal/handler、internal/middleware、internal/router、internal/pkg、migrations。答案校验和统计逻辑放在service层，重复提交检测使用唯一约束防止同一用户重复答卷。
