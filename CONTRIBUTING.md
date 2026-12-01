# 贡献指南

感谢关注 k8s-inspector。本文说明如何报告问题、提交改动，以及新增诊断规则时的约定。

## 项目定位与边界

- 本项目是**只读**巡检工具：只调用 Kubernetes API 的读接口，不创建、不修改、不删除集群中的任何资源。
- 不接受执行写操作的改动（例如自动重启 Pod、修改节点状态、清理资源）。
- 当前范围：Pod 与 Node 的诊断规则、文本与 JSON 报告、基于快照的两次巡检对比。

## 环境要求

- Go 1.26.0
- k8s.io/client-go v0.37.2（依赖已固定在 `go.mod`）

## 本地开发

```powershell
go mod tidy
go build -buildvcs=false ./...
go vet ./...
go test ./... -count=1
```

提交前以上三条（build、vet、test）必须全部通过，CI 会做同样的检查。

验证真实集群行为需要自备 kubeconfig，用 `-kubeconfig` 显式指定；kubeconfig 与快照文件不得提交到仓库。

## 新增一条诊断规则

1. 在 `internal/diagnose/rules.go` 中增加 `RuleID` 与 `Severity` 常量，编号沿用 `POD-NNN` / `NODE-NNN` 格式。
2. 在对应的诊断函数中产生 `Finding`，填写 Reason、Evidence、Suggestion；Evidence 应引用原始字段值（例如 `phase=Pending; pending_for=33s`），不要写结论。
3. 在对应的 `*_test.go` 中增加表驱动用例，至少覆盖：命中、正常反例、边界条件。
4. 断言 `RuleID` 与 `Severity`，不要只断言 Reason；新测试应能用"故意改坏实现"的方式验证会失败。
5. 更新 README 中的「规则编号与级别」表。
6. 运行全量测试。

## 输出约定

- 文本模式面向人阅读；`-json` 模式只输出 JSON，不得混入标题、提示或警告文本。
- 退出码：`0` 无诊断记录，`3` 至少一条诊断记录，`1` 处理失败，`2` 参数解析失败。退出码由本次诊断结果决定，与快照对比结果无关。
- 新增或调整输出字段时，同步更新 README。

## 提交信息

- 一句话说明改动内容，动词开头，例如：`报告对比增加采集范围核对`、`修复 JSON 模式混入文本输出`。
- 一个提交做一件事，避免混杂无关改动。

## 不要提交的内容

- kubeconfig、集群地址、令牌等凭据；
- 巡检快照文件（`.snapshot*.json`）；
- 编译产物与本地 IDE 配置。

上述文件已在 `.gitignore` 中忽略，提交前请确认 `git status` 干净。

## 许可证

本项目采用 [MIT License](LICENSE)。提交改动即表示同意以该许可证发布。