package diagnose

import corev1 "k8s.io/api/core/v1"

func NodeReadyStatus(node corev1.Node) (corev1.ConditionStatus, bool) {
	for _, condition := range node.Status.Conditions {
		if condition.Type == corev1.NodeReady {
			return condition.Status, true
		}
	}
	//“是否找到 Ready 条件”
	return "", false
}

func NeedsNodeAttention(node corev1.Node) bool {
	gotstatus, found := NodeReadyStatus(node)
	if found && gotstatus == corev1.ConditionTrue {
		return false
	}
	return true
}

func FindNodeFindings(node corev1.Node) []Finding {
	a := make([]Finding, 0)
	var reason, suggestion, evidence string
	status, found := NodeReadyStatus(node)
	for _, condition := range node.Status.Conditions {
		switch condition.Type {
		case corev1.NodeReady:
			evidence = condition.Message
		case corev1.NodeDiskPressure:
			if condition.Status == corev1.ConditionTrue {
				a = append(a, Finding{
					ResourceType: "Node",
					ResourceName: node.Name,
					Reason:       "DiskPressure",
					StateSource:  "current",
					Evidence:     condition.Message,
					Suggestion:   "检查节点磁盘空间、inode 使用率和 kubelet 驱逐事件",
					RuleID:       RuleIDDiskPressure,
					Severity:     SeverityWarning,
				})
			}
		case corev1.NodeMemoryPressure:
			if condition.Status == corev1.ConditionTrue {
				a = append(a, Finding{
					ResourceType: "Node",
					ResourceName: node.Name,
					Reason:       "MemoryPressure",
					StateSource:  "current",
					Evidence:     condition.Message,
					Suggestion:   "检查节点可用内存、Pod 的 requests/limits 和近期驱逐或 OOM 情况",
					RuleID:       RuleIDMemoryPressure,
					Severity:     SeverityWarning,
				})
			}
		case corev1.NodePIDPressure:
			if condition.Status == corev1.ConditionTrue {
				a = append(a, Finding{
					ResourceType: "Node",
					ResourceName: node.Name,
					Reason:       "PIDPressure",
					StateSource:  "current",
					Evidence:     condition.Message,
					Suggestion:   "检查节点可用 PID 和进程数量，定位进程数异常增长的 Pod；核对 kubelet 的 Pod PID 限制和 pid.available 驱逐阈值",
					RuleID:       RuleIDPIDPressure,
					Severity:     SeverityWarning,
				})
			}
		case corev1.NodeNetworkUnavailable:
			if condition.Status == corev1.ConditionTrue {
				a = append(a, Finding{
					ResourceType: "Node",
					ResourceName: node.Name,
					Reason:       "NetworkUnavailable",
					StateSource:  "current",
					Evidence:     condition.Message,
					Suggestion:   "检查 CNI 插件状态、节点网络配置和 kubelet 网络日志",
					RuleID:       RuleIDNetworkUnavailable,
					Severity:     SeverityWarning,
				})
			}
		}
	}

	if !found {
		reason = "ReadyConditionMissing"
		suggestion = "确认 kubelet 已完成注册并成功上报 Node 状态；检查 status.conditions 和 kube-node-lease 中对应的 Lease"
		evidence = "Node.status.conditions 中未找到 Ready 条件"
	} else if status == corev1.ConditionFalse {
		reason = "NodeNotReady"
		suggestion = "查看该节点的 Conditions 和 Events；检查 kubelet 状态、日志及节点到 API Server 的连通性"
	} else if status == corev1.ConditionUnknown {
		reason = "NodeReadyUnknown"
		suggestion = "检查该节点在 kube-node-lease 中的 Lease renewTime；确认 kubelet 状态、节点到 API Server 的连通性，并查看 kubelet 日志"

	}
	switch reason {
	case "NodeNotReady":
		a = append(a, Finding{
			ResourceType: "Node",
			ResourceName: node.Name,
			Reason:       reason,
			StateSource:  "current",
			Evidence:     evidence,
			Suggestion:   suggestion,
			RuleID:       RuleIDNodeNotReady,
			Severity:     SeverityCritical,
		})
	case "NodeReadyUnknown":
		a = append(a, Finding{
			ResourceType: "Node",
			ResourceName: node.Name,
			Reason:       reason,
			StateSource:  "current",
			Evidence:     evidence,
			Suggestion:   suggestion,
			RuleID:       RuleIDNodeReadyUnknown,
			Severity:     SeverityWarning,
		})
	case "ReadyConditionMissing":
		a = append(a, Finding{
			ResourceType: "Node",
			ResourceName: node.Name,
			Reason:       reason,
			StateSource:  "current",
			Evidence:     evidence,
			Suggestion:   suggestion,
			RuleID:       RuleIDConditionMissing,
			Severity:     SeverityWarning,
		})
	}

	return a
}
