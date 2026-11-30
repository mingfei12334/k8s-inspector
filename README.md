# k8s-inspector

[![CI](https://github.com/mingfei12334/k8s-inspector/actions/workflows/ci.yml/badge.svg)](https://github.com/mingfei12334/k8s-inspector/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mingfei12334/k8s-inspector)](https://github.com/mingfei12334/k8s-inspector/releases/latest)

面向 SRE 的只读 Kubernetes 巡检 CLI。项目目标是为运行中的集群生成带证据和排查建议的异常报告，并逐步支持巡检快照的变化对比。

## 第一版目标

1. 通过 kubeconfig 连接 Kubernetes API，查询集群版本。
2. 读取集群级 Node 和指定命名空间范围的 Pod。
3. 首批规则覆盖 Node 未就绪、容器反复崩溃、镜像拉取失败和持续 Pending。Pending 阈值默认 5 分钟，可通过 `-pending-threshold` 调整；规则阈值、正常反例与边界条件通过测试明确。
4. 每条发现包含稳定规则编号、资源定位、严重级别、状态证据与排查建议。
5. 输出终端结果和结构化 JSON 报告，并明确区分检查完成、发现异常与采集失败。

## 版本验收计划

以下为待验收里程碑。

| 阶段 | 能力 | 验收证据 |
| --- | --- | --- |
| 项目起点 | 创建客户端，查询实际集群版本 | kubeconfig 失败路径和真实集群输出 |
| 首版巡检 | 四类规则、终端和 JSON 报告 | 每条规则的正常、异常与边界测试；VMware 测试集群复现记录 |
| 报告对比 | 比较两次快照，列出新增、持续与消失的发现 | v1 已完成：身份键与三类结果有单测及真实集群四步验证；采集范围核对已实现并通过单测，真实集群警告待验证 |
| 开源发布 | CI、Linux/Windows 二进制、使用和贡献说明、开源许可证 | CI 与 `v0.1.0` 跨平台发布已完成；许可证已采用 MIT；贡献说明待补 |

报告对比应记录采集范围与失败项。采集不完整或范围改变时，应明确报告比较限制，问题恢复需有对应状态证据。

## 规则与测试约定

- 每条规则说明检查字段、触发条件、严重级别与正常反例。
- 采集、规则判断与报告输出分别组织，规则能够通过固定输入独立测试。
- 将已完成的 Job、正常初始化中的 Pod 等情况纳入适用规则的反例和边界设计。
- 为首批规则提供可在测试集群复现的操作、预期报告和清理步骤。
- 对性能和兼容性的描述附上实际测试环境与测量方法。

## 当前状态

已实现的能力：

- 通过 kubeconfig 连接 Kubernetes API，查询集群版本、指定命名空间的 Pod 和集群 Node，并支持配置 API 请求时限。
- 输出 Pod 的 NAMESPACE、NAME、PHASE、READY、RESTARTS 表格及 Pod 数量，汇总普通容器的就绪数量和重启次数。
- Pod 诊断覆盖 ImagePullBackOff、ErrImagePull、CrashLoopBackOff、当前与上次 OOMKilled、PodReady=False，以及超过配置阈值的 Pending；Node 诊断覆盖 Ready=False/Unknown/缺失、DiskPressure、MemoryPressure、PIDPressure 和 NetworkUnavailable。
- 支持文本和 `-json` 结构化诊断报告。JSON Finding 包含 namespace、resource_type、resource_name、container、reason、state_source、evidence、suggestion、rule_id 和 severity；namespace、container、evidence、suggestion 为空时省略，rule_id 与 severity 每条必带。Pod 文本诊断行输出 Evidence、状态来源、规则编号与级别，Node 文本诊断行还输出 Suggestion。
- 支持基于快照的报告对比：`-snapshot` 指定快照文件，与上次巡检结果比较后输出 ADDED（新增）、PERSISTENT（持续）、RESOLVED（消除）三组；身份键由 rule_id、资源定位与 state_source 组成，Evidence 与 Suggestion 变化不改变身份。对比前核对快照记录的 namespace 与集群版本，与本次不一致时先输出警告。

验证情况：

- 2026-11-17，全部现有项目测试通过，覆盖容器汇总、规则判断、无诊断发现、当前异常与上次终止信息共存，以及容器恢复运行后仍保留上次 OOM 记录等场景。
- 同日，本地模拟 Kubernetes API 验证了文本与 JSON 报告中的记录内容和状态来源；两种输出模式在发现诊断记录时均返回 3，标准错误输出为空。
- 此前已从 Windows 使用 kubeconfig 访问 VMware 中的 Linux 集群，查询到 Kubernetes v1.35.2，并完成 default、cka-hpa 命名空间的 Pod 列表查询。
- 2026-11-27，`go test ./...`、`go vet ./...` 和 `go build -buildvcs=false ./...` 通过；`-pending-threshold 0s` 在访问集群前被参数校验拒绝。
- 2026-11-28，Finding 增加 `rule_id` 与 `severity`：13 条规则各带稳定编号与级别，单元测试逐条断言；真实集群文本与 JSON 输出验证通过（PodNotReady 输出 `POD-005` / `warning`）。
- 2026-11-29/30，报告对比在 VMware 集群完成端到端验证：首次运行生成快照；同一 Pod 的 CrashLoopBackOff 与 PodNotReady 分别正确归入 ADDED 与 PERSISTENT；删除实验 Pod 后两条均归入 RESOLVED，退出码恢复 0。
- 2026-12-01，采集范围核对（`ScopeWarnings`）实现并通过单元测试，覆盖 namespace 不一致、集群版本不一致、完全一致三种场景，且断言警告文案确实包含两边的具体值（并用"故意改坏"验证断言有效）；真实集群的警告输出尚待验证记录。
- 2026-12-01，GitHub Actions CI 上线（build、vet、test）；接入 GoReleaser 发布流水线，推送 tag `v0.1.0` 后自动产出 linux/windows × amd64/arm64 四个平台压缩包与校验和文件。

待完成：

- 新诊断功能在真实集群中的故障复现、报告演示与清理验证。
- 在 VMware 集群复现持续 Pending 并验收报告；该规则目前已通过构造对象测试，尚无真实集群复现记录。
- 元数据核对的真实集群警告输出尚待验证记录；贡献说明（CONTRIBUTING.md）待补。

依赖固定为 k8s.io/client-go v0.37.2，模块要求 Go 1.26.0。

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

## 下载与运行

无需安装 Go：从 [Releases](https://github.com/mingfei12334/k8s-inspector/releases/latest) 下载对应平台的压缩包（linux/windows × amd64/arm64），解压后直接运行：

```powershell
.\k8s-inspector.exe -kubeconfig .\kubeconfig -namespace default
```

版本号由 tag 决定（例如 `v0.1.0`）；从源码构建运行的方法见下一节。

## 开发与运行

在项目目录执行。显式 -kubeconfig 路径优先；未指定路径时，从当前用户目录下读取 .kube/config。默认路径、显式路径优先级及获取用户目录失败的情况已在临时环境验证。项目目录中的 kubeconfig 可通过下方命令显式使用。

~~~powershell
go mod tidy
go run . -help
go run . -kubeconfig .\kubeconfig -namespace cka-hpa -timeout 5s -pending-threshold 5m
~~~

运行时需要提供可访问目标集群的 kubeconfig。真实集群验收结果为输出目标集群的实际版本。`-namespace` 选择命名空间，默认值为 `cka-hpa`，要求非空；`-timeout` 设置 Kubernetes API 请求时限，默认 `5s`；`-pending-threshold` 设置 Pending Pod 的诊断阈值，默认 `5m`，必须大于零；`-snapshot` 指定快照文件路径，默认空，非空时与上次快照对比并写回，详见下方“报告对比”小节。错误信息写入标准错误输出；退出码含义见下方“退出码”小节。

## 报告对比

`-snapshot` 指定快照文件路径，程序巡检完成后：

1. 文件不存在：输出"首次运行，无历史快照"，随后把本次结果写入该文件；
2. 文件存在：读取上次快照，与本次结果按身份键比较，输出三组：
   - `ADDED`：本次新出现；
   - `PERSISTENT`：两次都有；
   - `RESOLVED`：上次有、本次已消失。

身份键由 `rule_id`、resource_type、namespace、resource_name、container、state_source 组成；Evidence 与 Suggestion 的变化不改变身份。对比与写回在文本和 `-json` 两种模式下都会执行。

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

退出码由本次诊断结果决定，与对比结果无关：本次有发现返回 `3`，哪怕全部来自上次（PERSISTENT）；本次无发现返回 `0`，哪怕上次的异常已全部 RESOLVED。采集范围不一致时程序仍照常对比，只先输出警告，见上文。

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

检查退出码时，先构建并直接运行程序。`go run` 命令的退出状态不等同于程序自身的退出码。在项目目录的 PowerShell 中执行：

```powershell
go build -o .\k8s-inspector.exe .
.\k8s-inspector.exe -kubeconfig .\kubeconfig -namespace cka-hpa -timeout 5s -pending-threshold 5m
$LASTEXITCODE
```

在运行程序后立即读取 `$LASTEXITCODE`，即可查看该次程序执行的退出码。

## 客户端创建流程

`internal/kube/client.go` 中的 `NewKubeClient` 按以下步骤创建客户端。

- 使用 clientcmd.BuildConfigFromFlags 读取指定 kubeconfig。
- 将返回配置的 Timeout 设为函数参数 timeout。
- 使用 kubernetes.NewForConfig 创建客户端。
- 检查每个调用的错误，带上必要上下文返回给调用方。

## 诊断来源记录

current 信息来自当前容器的State \
last_termination 信息来自容器的 LastTerminationState \
容器最近一次终止状态不能判断pod的当前状态 \

示例
```text
命名空间/Pod名 容器名 原因 状态来源
ops/demo api CrashLoopBackOff current
ops/demo api OOMKilled last_termination
```
当状态来源为current时，诊断的报错原因为CrashLoopBackOff \
当状态来源为last_termination时，api 容器上一次终止原因为 OOMKilled，不能据此判断它当前仍处于终止状态 \


## 官方资料

- [client-go](https://github.com/kubernetes/client-go)
- [集群外认证示例](https://github.com/kubernetes/client-go/tree/master/examples/out-of-cluster-client-configuration)

## 许可证

本项目采用 [MIT License](LICENSE)。
