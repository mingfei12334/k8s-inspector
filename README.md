# k8s-inspector

[![CI](https://github.com/mingfei12334/k8s-inspector/actions/workflows/ci.yml/badge.svg)](https://github.com/mingfei12334/k8s-inspector/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mingfei12334/k8s-inspector)](https://github.com/mingfei12334/k8s-inspector/releases/latest)

面向 SRE 的只读 Kubernetes 巡检 CLI：读取 Pod 与 Node 状态，输出带稳定规则编号、严重级别、状态证据和排查建议的异常报告，并支持两次巡检结果的快照对比。程序只调用 Kubernetes API 的读接口，不修改集群中的任何资源。

## 功能特性

- **只读巡检**：通过 kubeconfig 连接集群，查询集群版本、指定命名空间的 Pod 与集群 Node，API 请求时限可配置。
- **13 条诊断规则**：Pod 侧覆盖镜像拉取失败、容器反复崩溃、OOMKilled（当前状态与上次终止）、Pod 未就绪与持续 Pending；Node 侧覆盖未就绪、Ready 条件缺失，以及 Disk、Memory、PID、Network 四类压力条件。
- **结构化报告**：文本与 `-json` 双模式输出；每条发现携带稳定 `rule_id`、`severity`、状态证据与排查建议。
- **快照对比**：`-snapshot` 记录本次结果并与上次比较，输出新增（ADDED）、持续（PERSISTENT）、消除（RESOLVED）三组；对比前核对 namespace 与集群版本，采集范围不一致时先给出警告。
- **明确的退出码**：区分"巡检完成无异常""巡检完成有异常""程序处理失败""参数解析失败"四种情况。
- **持续集成与发布**：GitHub Actions 执行 build、vet、test；推送 tag 后由 GoReleaser 产出 linux/windows × amd64/arm64 压缩包与校验和。

## 快速开始

### 下载二进制

无需安装 Go。从 [Releases](https://github.com/mingfei12334/k8s-inspector/releases/latest) 下载对应平台的压缩包（linux/windows × amd64/arm64），解压后直接运行：

```powershell
.\k8s-inspector.exe -kubeconfig .\kubeconfig -namespace default
```

版本号由 tag 决定（例如 `v0.1.0`）。

### 从源码运行

```powershell
go mod tidy
go run . -help
go run . -kubeconfig .\kubeconfig -namespace cka-hpa -timeout 5s -pending-threshold 5m
```

运行时需要提供可访问目标集群的 kubeconfig。`-kubeconfig` 显式指定时优先使用；为空时读取当前用户目录下的 `.kube/config`——默认路径、显式路径优先级及获取用户目录失败的情况已在临时环境验证。

### 参数

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `-kubeconfig` | 空 | kubeconfig 路径；为空时读取 `.kube/config` |
| `-namespace` | `cka-hpa` | 巡检的命名空间，要求非空 |
| `-timeout` | `5s` | Kubernetes API 请求时限 |
| `-pending-threshold` | `5m` | Pending Pod 判定为异常的阈值，必须大于零 |
| `-snapshot` | 空 | 快照文件路径；非空时与上次快照对比并写回，见"报告对比" |
| `-json` | `false` | 输出结构化 JSON 报告 |

错误信息写入标准错误输出；退出码含义见"退出码"小节。真实集群验收结果为输出目标集群的实际版本。

## 报告对比

`-snapshot` 指定快照文件路径，程序巡检完成后：

1. 文件不存在：输出"首次运行，无历史快照"，随后把本次结果写入该文件；
2. 文件存在：读取上次快照，与本次结果按身份键比较，输出三组：
   - `ADDED`：本次新出现；
   - `PERSISTENT`：两次都有；
   - `RESOLVED`：上次有、本次已消失。

身份键由 `rule_id`、resource_type、namespace、resource_name、container、state_source 组成；Evidence 与 Suggestion 的变化不改变身份。对比与写回在文本和 `-json` 两种模式下都会执行。

`-json` 模式下对比结果不会以文本形式混入输出：带 `-snapshot` 时输出一个对象，包含 `findings`、`warnings`（采集范围警告）以及 `added`、`persistent`、`resolved` 三组（无内容时省略）；不带 `-snapshot` 时仍输出 Finding 数组本身，便于脚本直接处理。

对比前还会核对两次采集的范围：快照记录的 `namespace`、`cluster_version` 与本次运行不一致时，先逐条输出警告，再照常对比。警告不阻断流程，但此时对比结果可能失真——例如 namespace 改变会让旧记录全部显示为 RESOLVED、新记录全部显示为 ADDED。警告写入标准输出。

快照文件为 JSON，包含采集时间、命名空间、集群版本与 Finding 数组：

```json
{
  "captured_at": "2026-11-29T23:41:42.4869327+08:00",
  "namespace": "default",
  "cluster_version": "v1.35.2",
  "findings": []
}
```

```powershell
.\k8s-inspector.exe -kubeconfig .\kubeconfig -namespace default -snapshot .\snapshot.json
```

退出码由本次诊断结果决定，与对比结果无关：本次有发现返回 `3`，哪怕全部来自上次（PERSISTENT）；本次无发现返回 `0`，哪怕上次的异常已全部 RESOLVED。采集范围不一致时程序仍照常对比，只先输出警告。

## 退出码

下表说明编译后的可执行程序自身的退出码，文本与 JSON 输出使用相同规则。

| 退出码 | 含义 |
| --- | --- |
| `0` | 巡检完成，没有诊断记录。 |
| `1` | 程序处理失败，例如参数值校验、配置加载、客户端创建、API 查询或报告处理失败。 |
| `2` | 命令行参数解析失败，例如未知参数或无法解析的参数值。 |
| `3` | 巡检完成，至少存在一条诊断记录；记录来源可能为 `current` 或 `last_termination`。 |

`3` 表示本次报告有诊断发现，不代表所有记录都是当前故障。即使容器已恢复运行，只要报告中仍有上次 OOM 的记录，退出码也为 `3`。`0` 仅表示本次查询范围内没有命中已实现的规则，不能据此认定整个集群完全健康。

参数解析与参数值校验的例子：`-timeout abc` 无法解析为时长，返回 `2`；`-timeout 0s` 和 `-pending-threshold 0s` 可以解析，但不满足正值要求，返回 `1`。`-h` 或 `-help` 显示帮助后返回 `0`，不执行巡检。

检查退出码时，先构建并直接运行程序——`go run` 的退出状态不等同于程序自身的退出码：

```powershell
go build -o .\k8s-inspector.exe .
.\k8s-inspector.exe -kubeconfig .\kubeconfig -namespace cka-hpa -timeout 5s -pending-threshold 5m
$LASTEXITCODE
```

## 规则编号与级别

每条 Finding 携带稳定的 `rule_id` 和 `severity`，用于报告对比、告警去重和排序；编号不随 Reason 文案变化。`severity` 取值 `critical` 或 `warning`。

| 规则编号 | 资源 | Reason | 级别 |
| --- | --- | --- | --- |
| POD-001 | Pod 容器 | ImagePullBackOff | warning |
| POD-002 | Pod 容器 | ErrImagePull | warning |
| POD-003 | Pod 容器 | CrashLoopBackOff | critical |
| POD-004 | Pod 容器 | OOMKilled（current 与 last_termination，由 state_source 区分） | critical |
| POD-005 | Pod | PodNotReady | warning |
| POD-006 | Pod | PodPendingTooLong | warning |
| NODE-001 | Node | NodeNotReady | critical |
| NODE-002 | Node | NodeReadyUnknown | warning |
| NODE-003 | Node | ReadyConditionMissing | warning |
| NODE-004 | Node | DiskPressure | warning |
| NODE-005 | Node | MemoryPressure | warning |
| NODE-006 | Node | PIDPressure | warning |
| NODE-007 | Node | NetworkUnavailable | warning |

## 设计说明

### 分层结构

- `internal/kube`：采集层。创建客户端，查询集群版本、Pod 与 Node。
- `internal/diagnose`：诊断层。规则判断与 Finding 结构，可脱离集群用固定输入独立测试。
- 根包：输出层。文本与 JSON 报告、快照存取与对比、命令行入口。

### 客户端创建流程

`internal/kube/client.go` 中的 `NewKubeClient` 按以下步骤创建客户端：

- 使用 `clientcmd.BuildConfigFromFlags` 读取指定 kubeconfig；
- 将返回配置的 `Timeout` 设为函数参数 timeout；
- 使用 `kubernetes.NewForConfig` 创建客户端；
- 检查每个调用的错误，带上必要上下文返回给调用方。

### 诊断来源：current 与 last_termination

- `current` 来自当前容器的 `State`；
- `last_termination` 来自容器的 `LastTerminationState`。

容器最近一次的终止状态不能代表 Pod 的当前状态。示例：

```text
命名空间/Pod名 容器名 原因 状态来源
ops/demo api CrashLoopBackOff current
ops/demo api OOMKilled last_termination
```

上例中 `current` 记录表示容器当前处于 CrashLoopBackOff；`last_termination` 记录表示 `api` 容器上一次终止原因是 OOMKilled，不能据此判断它当前仍处于终止状态。

### 规则与测试约定

- 每条规则说明检查字段、触发条件、严重级别与正常反例；
- 采集、规则判断与报告输出分别组织，规则能够通过固定输入独立测试；
- 已完成的 Job、正常初始化中的 Pod 等情况纳入适用规则的反例和边界设计；
- 为首批规则提供可在测试集群复现的操作、预期报告和清理步骤；
- 对性能和兼容性的描述附上实际测试环境与测量方法。

## 验证记录

- 2026-11-17，全部现有项目测试通过，覆盖容器汇总、规则判断、无诊断发现、当前异常与上次终止信息共存，以及容器恢复运行后仍保留上次 OOM 记录等场景。
- 同日，本地模拟 Kubernetes API 验证了文本与 JSON 报告中的记录内容和状态来源；两种输出模式在发现诊断记录时均返回 `3`，标准错误输出为空。
- 此前已从 Windows 使用 kubeconfig 访问 VMware 中的 Linux 集群，查询到 Kubernetes v1.35.2，并完成 default、cka-hpa 命名空间的 Pod 列表查询。
- 2026-11-27，`go test ./...`、`go vet ./...` 和 `go build -buildvcs=false ./...` 通过；`-pending-threshold 0s` 在访问集群前被参数校验拒绝。
- 2026-11-28，Finding 增加 `rule_id` 与 `severity`：13 条规则各带稳定编号与级别，单元测试逐条断言；真实集群文本与 JSON 输出验证通过（PodNotReady 输出 `POD-005` / `warning`）。
- 2026-11-29/30，报告对比在 VMware 集群完成端到端验证：首次运行生成快照；同一 Pod 的 CrashLoopBackOff 与 PodNotReady 分别正确归入 ADDED 与 PERSISTENT；删除实验 Pod 后两条均归入 RESOLVED，退出码恢复 `0`。
- 2026-12-01，采集范围核对（`ScopeWarnings`）实现并通过单元测试，覆盖 namespace 不一致、集群版本不一致、完全一致三种场景，断言警告文案包含两边的具体值，并用"故意改坏"验证断言有效。
- 同日，在 VMware 集群验证范围警告：手工改错快照中的 namespace 与 cluster_version 后再次运行，程序先输出两条不一致警告，随后照常完成 ADDED/PERSISTENT/RESOLVED 对比，退出码不受影响。
- 2026-12-01，GitHub Actions CI 上线（build、vet、test）；接入 GoReleaser 发布流水线，推送 tag `v0.1.0` 后自动产出 linux/windows × amd64/arm64 四个平台压缩包与校验和文件。
- 同日，在 VMware 集群复现持续 Pending 并验证阈值边界：`pending-demo`（请求 64 核 CPU，无法调度到节点）在 `Pending` 状态 33 秒时，`-pending-threshold 10s` 输出 `PodPendingTooLong`（`POD-006` / warning）并返回 `3`；改用 `-pending-threshold 5m` 后同一 Pod 不再命中该规则，返回 `0`。
- 同日，在 VMware 集群复现镜像拉取失败并抓到完整状态迁移：Pod 创建后 0.1 秒报 `PodNotReady`（`POD-005`），4.7 秒首次出现 `ErrImagePull`（`POD-002`），19.6 秒后转入 `ImagePullBackOff`（`POD-001`）；两条镜像规则的 Evidence 均为压缩后的 kubelet 原始原因（`Back-off pulling image "...": …: 400 Bad Request`），删除 Pod 后巡检返回 `0`。

## 里程碑

| 阶段 | 能力 | 状态 |
| --- | --- | --- |
| 项目起点 | 创建客户端，查询实际集群版本 | 完成：kubeconfig 失败路径与真实集群输出已验证 |
| 首版巡检 | 首批规则、终端与 JSON 报告 | 完成：规则的正常、异常与边界测试；VMware 集群复现记录 |
| 报告对比 | 比较两次快照，列出新增、持续与消失 | 完成：身份键、三类结果、采集范围核对均有单测与真实集群验证 |
| 开源发布 | CI、跨平台二进制、使用说明、许可证 | 完成：CI 与 `v0.1.0` 发布、MIT 许可证、贡献指南 |

报告对比应记录采集范围与失败项。采集不完整或范围改变时，应明确报告比较限制，问题恢复需有对应状态证据。

## 待完成

- Node 侧规则的异常态复现：当前三个节点均 Ready，只验证过正常态下不误报。

依赖固定为 `k8s.io/client-go v0.37.2`，模块要求 Go 1.26.0。

## 开发与测试

```powershell
go build -buildvcs=false ./...
go vet ./...
go test ./... -count=1
```

CI（`.github/workflows/ci.yml`）在每次推送与 PR 时对 master 执行 build、vet、test；发布流水线（`.github/workflows/release.yml`）在推送 `v*` tag 时由 GoReleaser 构建四个平台的压缩包并创建 Release。

## 官方资料

- [client-go](https://github.com/kubernetes/client-go)
- [集群外认证示例](https://github.com/kubernetes/client-go/tree/master/examples/out-of-cluster-client-configuration)

## 贡献

欢迎提交 issue 与 pull request。开始之前请阅读 [CONTRIBUTING.md](CONTRIBUTING.md)，其中说明了本地验证命令、新增诊断规则的步骤与提交约定。

## 许可证

本项目采用 [MIT License](LICENSE)。