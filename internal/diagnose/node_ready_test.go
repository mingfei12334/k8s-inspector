package diagnose

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// NodeReadyStatus 覆盖 Ready 条件存在时的状态和 found 返回值。
func TestNodeReadyStatus(t *testing.T) {
	node := corev1.Node{
		Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{
				{Type: corev1.NodeReady, Status: corev1.ConditionFalse},
			},
		},
	}
	gotStatus, found := NodeReadyStatus(node)
	if gotStatus != corev1.ConditionFalse {
		t.Fatalf("NodeReadyStatus(%v) = %v, want %v", node, gotStatus, node.Status.Conditions[0].Status)
	}
	if found != true {
		t.Fatalf("NodeReadyStatus(%v) = %v, want %v", node, found, true)
	}
}

// 没有 Conditions 时返回空状态和 false。
func TestNodeReadyStatus2ReadyStatus(t *testing.T) {
	node := corev1.Node{
		Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{},
		},
	}
	gotStatus, found := NodeReadyStatus(node)
	if gotStatus != "" {
		t.Fatalf("NodeReadyStatus(%v) = %q, want empty status", node, gotStatus)
	}
	if found != false {
		t.Fatalf("NodeReadyStatus(%v) = %v, want %v", node, found, false)
	}
}

// Ready 条件为 True 时返回 ConditionTrue。
func TestNodeReadyStatus2TrueStatus(t *testing.T) {
	node := corev1.Node{
		Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{
				{Type: corev1.NodeReady, Status: corev1.ConditionTrue},
			},
		},
	}
	gotStatus, found := NodeReadyStatus(node)
	if gotStatus != corev1.ConditionTrue {
		t.Fatalf("NodeReadyStatus(%v) = %v, want %v", node, gotStatus, corev1.ConditionTrue)
	}
	if found != true {
		t.Fatalf("NodeReadyStatus(%v) = %v, want %v", node, found, true)
	}
}

// Ready 条件为 Unknown 时返回 ConditionUnknown。
func TestNodeReadyStatus2Unknown(t *testing.T) {
	node := corev1.Node{
		Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{
				{Type: corev1.NodeReady, Status: corev1.ConditionUnknown},
			},
		},
	}
	gotStatus, found := NodeReadyStatus(node)
	if gotStatus != corev1.ConditionUnknown {
		t.Fatalf("NodeReadyStatus(%v) = %v, want %v", node, gotStatus, corev1.ConditionUnknown)
	}
	if found != true {
		t.Fatalf("NodeReadyStatus(%v) = %v, want %v", node, found, true)
	}
}

// NeedsNodeAttention 覆盖 Ready 状态和 Ready 条件缺失时的判断。
func TestIsNeedsNodeAttention(t *testing.T) {
	node := corev1.Node{
		Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{
				{Type: corev1.NodeReady, Status: corev1.ConditionTrue},
			},
		},
	}
	IsNeed := NeedsNodeAttention(node)
	if IsNeed != false {
		t.Fatalf("IsNeed(%v) = %v, want %v", node, IsNeed, false)
	}
}

// Ready 为 False 时需要关注节点。
func TestIsNeedsAttention(t *testing.T) {
	node := corev1.Node{
		Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{
				{Type: corev1.NodeReady, Status: corev1.ConditionFalse},
			},
		},
	}
	IsNeed := NeedsNodeAttention(node)
	if IsNeed != true {
		t.Fatalf("IsNeed(%v) = %v, want %v", node, IsNeed, true)
	}

}

// Ready 为 Unknown 时需要关注节点。
func TestIsNeedsAttention2Unkonw(t *testing.T) {
	node := corev1.Node{
		Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{
				{Type: corev1.NodeReady, Status: corev1.ConditionUnknown},
			},
		},
	}
	IsNeed := NeedsNodeAttention(node)
	if IsNeed != true {
		t.Fatalf("IsNeed(%v) = %v, want %v", node, IsNeed, true)
	}
}

// 没有 Ready 条件时需要关注节点。
func TestIsNeedsAttention2null(t *testing.T) {
	node := corev1.Node{
		Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{},
		},
	}
	IsNeed := NeedsNodeAttention(node)
	if IsNeed != true {
		t.Fatalf("IsNeed(%v) = %v, want %v", node, IsNeed, true)
	}
}

// FindNodeFindings 对 Ready 节点不生成诊断结果。
func TestFindNodeFindings(t *testing.T) {
	node := corev1.Node{
		Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{
				{Type: corev1.NodeReady, Status: corev1.ConditionTrue},
			},
		},
	}
	findings := FindNodeFindings(node)
	if len(findings) != 0 {
		t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, []string{})
	}
}

// TestFindNodeFindings2 使用表格验证不同节点输入对应的 Finding 元数据。
func TestFindNodeFindings2(t *testing.T) {
	cases := []struct {
		name           string
		tpye           string
		reason         string
		statusresource string
		ruleID         string
		severity       string
		api            corev1.Node
	}{
		{
			name:           "worker-a",
			tpye:           "Node",
			reason:         "NodeNotReady",
			ruleID:         "NODE-001",
			severity:       "critical",
			statusresource: "current",
			api: corev1.Node{
				ObjectMeta: metav1.ObjectMeta{Name: "worker-a"},
				Status: corev1.NodeStatus{
					Conditions: []corev1.NodeCondition{
						{
							Type:   corev1.NodeReady,
							Status: corev1.ConditionFalse,
						},
					},
				},
			},
		},
		{
			name:           "worker-b",
			tpye:           "Node",
			reason:         "NodeReadyUnknown",
			ruleID:         "NODE-002",
			severity:       "warning",
			statusresource: "current",
			api: corev1.Node{
				ObjectMeta: metav1.ObjectMeta{Name: "worker-b"},
				Status: corev1.NodeStatus{
					Conditions: []corev1.NodeCondition{
						{Type: corev1.NodeReady, Status: corev1.ConditionUnknown},
					},
				},
			},
		},
		{
			name:           "worker-c",
			tpye:           "Node",
			reason:         "ReadyConditionMissing",
			ruleID:         "NODE-003",
			severity:       "warning",
			statusresource: "current",
			api: corev1.Node{
				ObjectMeta: metav1.ObjectMeta{Name: "worker-c"},
				Status: corev1.NodeStatus{
					Conditions: []corev1.NodeCondition{},
				},
			},
		},
		{
			name:           "worker-disk",
			tpye:           "Node",
			reason:         "DiskPressure",
			ruleID:         "NODE-004",
			severity:       "warning",
			statusresource: "current",
			api: corev1.Node{
				ObjectMeta: metav1.ObjectMeta{Name: "worker-disk"},
				Status: corev1.NodeStatus{
					Conditions: []corev1.NodeCondition{
						{Type: corev1.NodeReady, Status: corev1.ConditionTrue},
						{Type: corev1.NodeDiskPressure, Status: corev1.ConditionTrue},
					},
				},
			},
		},
		{
			name:           "worker-memory",
			tpye:           "Node",
			reason:         "MemoryPressure",
			ruleID:         "NODE-005",
			severity:       "warning",
			statusresource: "current",
			api: corev1.Node{
				ObjectMeta: metav1.ObjectMeta{Name: "worker-memory"},
				Status: corev1.NodeStatus{
					Conditions: []corev1.NodeCondition{
						{Type: corev1.NodeReady, Status: corev1.ConditionTrue},
						{Type: corev1.NodeMemoryPressure, Status: corev1.ConditionTrue},
					},
				},
			},
		},
		{
			name:           "worker-pid",
			tpye:           "Node",
			reason:         "PIDPressure",
			ruleID:         "NODE-006",
			severity:       "warning",
			statusresource: "current",
			api: corev1.Node{
				ObjectMeta: metav1.ObjectMeta{Name: "worker-pid"},
				Status: corev1.NodeStatus{
					Conditions: []corev1.NodeCondition{
						{Type: corev1.NodeReady, Status: corev1.ConditionTrue},
						{Type: corev1.NodePIDPressure, Status: corev1.ConditionTrue},
					},
				},
			},
		},
		{
			name:           "worker-network",
			tpye:           "Node",
			reason:         "NetworkUnavailable",
			ruleID:         "NODE-007",
			severity:       "warning",
			statusresource: "current",
			api: corev1.Node{
				ObjectMeta: metav1.ObjectMeta{Name: "worker-network"},
				Status: corev1.NodeStatus{
					Conditions: []corev1.NodeCondition{
						{Type: corev1.NodeReady, Status: corev1.ConditionTrue},
						{Type: corev1.NodeNetworkUnavailable, Status: corev1.ConditionTrue},
					},
				},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			findings := FindNodeFindings(tc.api)
			if len(findings) != 1 {
				t.Fatalf("FindNodeFindings(%v) = %v, want %v", tc.api, findings, 1)
			}
			if tc.name != findings[0].ResourceName || tc.tpye != findings[0].ResourceType || tc.reason != findings[0].Reason || tc.statusresource != findings[0].StateSource || tc.ruleID != findings[0].RuleID || tc.severity != findings[0].Severity {
				t.Fatalf("FindNodeFindings(%v) = %v, want %v", tc.api, findings, 1)
			}
		})
	}
}

// DiskPressure 和 NodeNotReady 同时存在时，验证 Evidence 与排查建议。
func TestFindNodeFindings2condition(t *testing.T) {
	node := corev1.Node{
		Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{
				{Type: corev1.NodeReady, Status: corev1.ConditionFalse, Message: "test message"},
				{Type: corev1.NodeDiskPressure, Status: corev1.ConditionTrue, Message: "nodefs 空闲空间低于驱逐阈值"},
			},
		},
	}
	findings := FindNodeFindings(node)
	if len(findings) != 2 {
		t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, 2)
	}
	var MetDiskPressure, MetNodeNotReady bool
	for _, condition := range findings {
		switch condition.Reason {
		case "DiskPressure":
			MetDiskPressure = true
			if condition.Evidence != "nodefs 空闲空间低于驱逐阈值" {
				t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, condition.Evidence, condition)
			}
			if condition.Suggestion != "检查节点磁盘空间、inode 使用率和 kubelet 驱逐事件" {
				t.Fatalf("Suggestion = %q, want %q", condition.Suggestion, "检查节点磁盘空间、inode 使用率和 kubelet 驱逐事件")
			}
		case "NodeNotReady":
			if condition.Evidence != "test message" {
				t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, condition.Evidence, condition)
			}
			MetNodeNotReady = true
		}
	}
	if !MetDiskPressure || !MetNodeNotReady {
		t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, []corev1.NodeCondition{})
	}
}

// MemoryPressure 和 NodeNotReady 同时存在时，验证对应 Finding。
func TestFindNodeFindings2Condition(t *testing.T) {
	node := corev1.Node{
		Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{
				{Type: corev1.NodeReady, Status: corev1.ConditionFalse},
				{Type: corev1.NodeMemoryPressure, Status: corev1.ConditionTrue},
			},
		},
	}
	findings := FindNodeFindings(node)
	if len(findings) != 2 {
		t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, 2)
	}
	var MetMemoryPressure, MetNodeNotReady bool
	for _, condition := range findings {
		switch condition.Reason {
		case "MemoryPressure":
			MetMemoryPressure = true
			if condition.Suggestion != "检查节点可用内存、Pod 的 requests/limits 和近期驱逐或 OOM 情况" {
				t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, []corev1.NodeCondition{})
			}
		case "NodeNotReady":
			MetNodeNotReady = true
			if condition.Suggestion != "查看该节点的 Conditions 和 Events；检查 kubelet 状态、日志及节点到 API Server 的连通性" {
				t.Fatalf("Suggestion = %q, want %q", condition.Suggestion, "查看该节点的 Conditions 和 Events；检查 kubelet 状态、日志及节点到 API Server 的连通性")
			}
		}

	}
	if !MetMemoryPressure || !MetNodeNotReady {
		t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, []corev1.NodeCondition{})
	}
}

// PIDPressure 和 NodeNotReady 同时存在时，验证对应 Finding。
func TestFindNodeFindings3Condition(t *testing.T) {
	node := corev1.Node{
		Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{
				{Type: corev1.NodeReady, Status: corev1.ConditionFalse},
				{Type: corev1.NodePIDPressure, Status: corev1.ConditionTrue},
			},
		},
	}
	findings := FindNodeFindings(node)
	if len(findings) != 2 {
		t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, 2)
	}
	var MetPIDPressure, MetNodeNotReady bool
	for _, condition := range findings {
		switch condition.Reason {
		case "PIDPressure":
			MetPIDPressure = true
			if condition.Suggestion != "检查节点可用 PID 和进程数量，定位进程数异常增长的 Pod；核对 kubelet 的 Pod PID 限制和 pid.available 驱逐阈值" {
				t.Fatalf("Suggestion = %q, want %q", condition.Suggestion, "检查节点可用 PID 和进程数量，定位进程数异常增长的 Pod；核对 kubelet 的 Pod PID 限制和 pid.available 驱逐阈值")
			}
		case "NodeNotReady":
			MetNodeNotReady = true
			if condition.Suggestion != "查看该节点的 Conditions 和 Events；检查 kubelet 状态、日志及节点到 API Server 的连通性" {
				t.Fatalf("Suggestion = %q, want %q", condition.Suggestion, "查看该节点的 Conditions 和 Events；检查 kubelet 状态、日志及节点到 API Server 的连通性")
			}
		}
	}
	if !MetPIDPressure || !MetNodeNotReady {
		t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, []corev1.NodeCondition{})
	}
}

// NetworkUnavailable 触发 Finding，并从 Condition.Message 读取 Evidence。
func TestFindNodeFindings4Condition(t *testing.T) {
	node := corev1.Node{
		Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{
				{Type: corev1.NodeReady, Status: corev1.ConditionTrue},
				{Type: corev1.NodeNetworkUnavailable, Status: corev1.ConditionTrue, Message: "TestMessage"},
			},
		},
	}
	findings := FindNodeFindings(node)
	if len(findings) != 1 {
		t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, 1)
	}
	var MetNetworkUnavailable bool
	for _, finding := range findings {
		switch finding.Reason {
		case "NetworkUnavailable":
			MetNetworkUnavailable = true
		}
		if finding.Evidence != "TestMessage" {
			t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, []corev1.NodeCondition{})
		}
		if finding.Suggestion != "检查 CNI 插件状态、节点网络配置和 kubelet 网络日志" {
			t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, []corev1.NodeCondition{})
		}
	}
	if !MetNetworkUnavailable {
		t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, "NetworkUnavailable")
	}
}

// 再次覆盖 NetworkUnavailable 的 Evidence 和排查建议。
func TestFindNodeFindingsCondition(t *testing.T) {
	node := corev1.Node{
		Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{
				{Type: corev1.NodeReady, Status: corev1.ConditionTrue},
				{Type: corev1.NodeNetworkUnavailable, Status: corev1.ConditionTrue, Message: "TestMessage"},
			},
		},
	}
	findings := FindNodeFindings(node)
	if len(findings) != 1 {
		t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, 1)
	}
	var MetNetworkUnavailable bool
	for _, finding := range findings {
		switch finding.Reason {
		case "NetworkUnavailable":
			MetNetworkUnavailable = true
		}
		if finding.Evidence != "TestMessage" {
			t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, []corev1.NodeCondition{})
		}
		if finding.Suggestion != "检查 CNI 插件状态、节点网络配置和 kubelet 网络日志" {
			t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, []corev1.NodeCondition{})
		}
	}
	if !MetNetworkUnavailable {
		t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, "NetworkUnavailable")
	}
}

// Ready 为 Unknown 且存在 PIDPressure 时，验证两条 Finding。
func TestFindNodeFindings5Condition(t *testing.T) {
	node := corev1.Node{
		Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{
				{Type: corev1.NodeReady, Status: corev1.ConditionUnknown, Message: "TestMessage"},
				{Type: corev1.NodePIDPressure, Status: corev1.ConditionTrue},
			},
		},
	}
	findings := FindNodeFindings(node)
	if len(findings) != 2 {
		t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, 2)
	}
	var MetPIDPressure, MetUnknown bool
	for _, condition := range findings {
		switch condition.Reason {
		case "PIDPressure":
			MetPIDPressure = true
			if condition.Suggestion != "检查节点可用 PID 和进程数量，定位进程数异常增长的 Pod；核对 kubelet 的 Pod PID 限制和 pid.available 驱逐阈值" {
				t.Fatalf("Suggestion = %q, want %q", condition.Suggestion, "检查节点可用 PID 和进程数量，定位进程数异常增长的 Pod；核对 kubelet 的 Pod PID 限制和 pid.available 驱逐阈值")
			}
		case "NodeReadyUnknown":
			MetUnknown = true
			if condition.Evidence != "TestMessage" {
				t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, []corev1.NodeCondition{})
			}
			if condition.Suggestion != "检查该节点在 kube-node-lease 中的 Lease renewTime；确认 kubelet 状态、节点到 API Server 的连通性，并查看 kubelet 日志" {
				t.Fatalf("Suggestion = %q, want %q", condition.Suggestion, "检查该节点在 kube-node-lease 中的 Lease renewTime；确认 kubelet 状态、节点到 API Server 的连通性，并查看 kubelet 日志")
			}
		}
	}
	if !MetPIDPressure || !MetUnknown {
		t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, []corev1.NodeCondition{})
	}
}

// Ready 条件缺失且存在 PIDPressure 时，验证两条 Finding。
func TestFindNodeFindings7Condition(t *testing.T) {
	node := corev1.Node{
		Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{
				{Type: corev1.NodePIDPressure, Status: corev1.ConditionTrue},
			},
		},
	}
	findings := FindNodeFindings(node)
	if len(findings) != 2 {
		t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, 2)
	}
	var MetPIDPressure, MetMissing bool
	for _, condition := range findings {
		switch condition.Reason {
		case "PIDPressure":
			MetPIDPressure = true
			if condition.Suggestion != "检查节点可用 PID 和进程数量，定位进程数异常增长的 Pod；核对 kubelet 的 Pod PID 限制和 pid.available 驱逐阈值" {
				t.Fatalf("Suggestion = %q, want %q", condition.Suggestion, "检查节点可用 PID 和进程数量，定位进程数异常增长的 Pod；核对 kubelet 的 Pod PID 限制和 pid.available 驱逐阈值")
			}
		case "ReadyConditionMissing":
			MetMissing = true
			if condition.Evidence != "Node.status.conditions 中未找到 Ready 条件" {
				t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, []corev1.NodeCondition{})
			}
			if condition.Suggestion != "确认 kubelet 已完成注册并成功上报 Node 状态；检查 status.conditions 和 kube-node-lease 中对应的 Lease" {
				t.Fatalf("Suggestion = %q, want %q", condition.Suggestion, "确认 kubelet 已完成注册并成功上报 Node 状态；检查 status.conditions 和 kube-node-lease 中对应的 Lease")
			}
		}
	}
	if !MetPIDPressure || !MetMissing {
		t.Fatalf("FindNodeFindings(%v) = %v, want %v", node, findings, []corev1.NodeCondition{})
	}
}
