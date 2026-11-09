# k8s-inspector

面向 SRE 的只读 Kubernetes 巡检 CLI。项目目标是为运行中的集群生成带证据和排查建议的异常报告，并逐步支持巡检快照的变化对比。

## 第一版目标

1. 通过 kubeconfig 连接 Kubernetes API，查询集群版本。
2. 读取集群级 Node 和指定命名空间范围的 Pod。
3. 首批实现四类规则，覆盖节点未就绪、容器反复崩溃、镜像拉取失败和持续 Pending。各条规则的阈值、正常反例与边界条件在实现时确定。
4. 每条发现包含稳定规则编号、资源定位、严重级别、状态证据与排查建议。
5. 输出终端结果和结构化 JSON 报告，并明确区分检查完成、发现异常与采集失败。

## 版本验收计划

以下为待验收里程碑。

| 阶段 | 能力 | 验收证据 |
| --- | --- | --- |
| 项目起点 | 创建客户端，查询实际集群版本 | kubeconfig 失败路径和真实集群输出 |
| 首版巡检 | 四类规则、终端和 JSON 报告 | 每条规则的正常、异常与边界测试；VMware 测试集群复现记录 |
| 报告对比 | 比较两次快照，列出新增、持续与消失的发现 | 资源标识和规则编号稳定；比较前核对集群、命名空间范围、规则版本与采集完整性 |
| 开源发布 | CI、Linux/Windows 二进制、使用和贡献说明、开源许可证 | 干净环境构建运行；测试通过；示例报告与可复现实验 |

报告对比应记录采集范围与失败项。采集不完整或范围改变时，应明确报告比较限制，问题恢复需有对应状态证据。

## 规则与测试约定

- 每条规则说明检查字段、触发条件、严重级别与正常反例。
- 采集、规则判断与报告输出分别组织，规则能够通过固定输入独立测试。
- 将已完成的 Job、正常初始化中的 Pod 等情况纳入适用规则的反例和边界设计。
- 为首批规则提供可在测试集群复现的操作、预期报告和清理步骤。
- 对性能和兼容性的描述附上实际测试环境与测量方法。

## 当前状态

已实现 kubeconfig 加载、请求时限配置、客户端创建与集群版本查询。构建和 go vet 已通过，本机模拟 API 验证版本查询成功、缺失配置与无效 CA 的错误返回。2026-11-08 从 Windows 使用项目目录内的 kubeconfig 查询 VMware 集群，返回 Kubernetes v1.35.2，退出 0。已实现 Pod 的 NAMESPACE、NAME、PHASE、READY、RESTARTS 对齐表格和数量输出，支持 -namespace 选择查询范围，当前开发默认值为 cka-hpa，显式空值会被拒绝。真实集群返回两个 Pod，READY 分别为 0/1 与 1/1，退出 0；本机不同名称长度的样例已验证列对齐。此前 default 空列表与模拟 403 错误输出已验证。多容器与缺失状态样例分别验证 READY 为 1/3 和 0/1；本机模拟重启样例验证 READY 为 1/2、RESTARTS 为 5；计数函数的八个临时边界用例已通过，项目内四个容器汇总子测试已通过，覆盖状态部分缺失、完全无状态、未声明状态与重启合计。命名空间参数已验证；规则诊断、JSON 报告与 Node 巡检为后续里程碑。

依赖固定为 k8s.io/client-go v0.37.2，模块要求 Go 1.26.0。已从 Windows 使用 kubeconfig 连接 VMware 中的 Linux 集群并验证版本查询。已实际验证版本接口和 default、cka-hpa 的 Pod 列表查询。

## 开发与运行

在项目目录执行。显式 -kubeconfig 路径优先；未指定路径时，从当前用户目录下读取 .kube/config。默认路径、显式路径优先级及获取用户目录失败的情况已在临时环境验证。项目目录中的 kubeconfig 可通过下方命令显式使用。

~~~powershell
go mod tidy
go run . -help
go run . -kubeconfig .\kubeconfig -namespace cka-hpa -timeout 5s
~~~

运行时需要提供可访问目标集群的 kubeconfig。真实集群验收结果为输出目标集群的实际版本。-namespace 选择命名空间，当前开发默认值为 cka-hpa，要求非空；-timeout 设置 Kubernetes API 请求时限。错误通过标准错误输出并以状态码 1 结束。

## 客户端创建流程

client.go 中的 newKubeClient 按以下步骤创建客户端。

- 使用 clientcmd.BuildConfigFromFlags 读取指定 kubeconfig。
- 将返回配置的 Timeout 设为函数参数 timeout。
- 使用 kubernetes.NewForConfig 创建客户端。
- 检查每个调用的错误，带上必要上下文返回给调用方。

## 官方资料

- [client-go](https://github.com/kubernetes/client-go)
- [集群外认证示例](https://github.com/kubernetes/client-go/tree/master/examples/out-of-cluster-client-configuration)
