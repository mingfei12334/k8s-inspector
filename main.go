package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"k8s-inspector/internal/diagnose"
	"k8s-inspector/internal/kube"
	"os"
	"path/filepath"
	"text/tabwriter"
	"time"
)

func run() int {
	namespace := flag.String("namespace", "cka-hpa", "Kubernetes namespace")
	kubeconfig := flag.String("kubeconfig", "", "kubeconfig 文件路径")
	pendingthreshold := flag.Duration("pending-threshold", 5*time.Minute, "Threshold for pending pods")
	timeout := flag.Duration("timeout", 5*time.Second, "Kubernetes API 请求时限")
	jsonFormat := flag.Bool("json", false, "Print out JSON format")
	snapshot := flag.String("snapshot", "", "Snapshot file path")

	flag.Parse()

	if *namespace == "" {
		fmt.Fprintln(os.Stderr, "请通过 -namespace 设置命名空间")
		return 1
	}
	if *kubeconfig == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		*kubeconfig = filepath.Join(home, ".kube", "config")
	}
	if *pendingthreshold <= 0 {
		fmt.Fprintln(os.Stderr, "-pending-threshold 必须大于 0，例如5m")
		return 1
	}
	if *timeout <= 0 {
		fmt.Fprintln(os.Stderr, "-timeout 必须大于 0，例如 5s")
		return 1
	}

	client, err := kube.NewKubeClient(*kubeconfig, *timeout)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	version, err := kube.ClusterVersion(client)
	if err != nil {
		fmt.Fprintln(os.Stderr, fmt.Errorf("查询集群版本失败: %w", err))
		return 1
	}

	if !*jsonFormat {
		fmt.Println("Kubernetes version:", version)
	}

	//巡检pod
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	pods, err := kube.ListPods(ctx, client, *namespace)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	//巡检node
	nodes, err := kube.ListNodes(ctx, client)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	//总切片allFinding,准备数据
	allFinding := make([]diagnose.Finding, 0)
	//pod的诊断记录
	for _, pod := range pods.Items {
		podFindings := diagnose.FindPodFindings(pod, *pendingthreshold)
		allFinding = append(allFinding, podFindings...) //... 会把切片展开成一条条记录，交给 append
	}
	//node的诊断记录
	for _, node := range nodes.Items {
		nodeFindings := diagnose.FindNodeFindings(node)
		allFinding = append(allFinding, nodeFindings...)
	}

	//退出码初始值
	exitCode := 0
	if len(allFinding) > 0 {
		exitCode = 3
	}

	//命中snapshot
	var warnings []string
	var added, persistent, resolved []diagnose.Finding
	if *snapshot != "" {
		prev, err := LoadSnapshot(*snapshot)
		if err != nil {
			if os.IsNotExist(err) {
				if !*jsonFormat {
					fmt.Println("首次运行，无历史快照")
				}
			} else {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
		} else {
			warnings = ScopeWarnings(prev, *namespace, version)
			added, persistent, resolved = diagnose.CompareFindings(prev.Findings, allFinding)
			if !*jsonFormat {
				for _, w := range warnings {
					fmt.Println(w)
				}
				fmt.Println("ADDED:")
				for _, a := range added {
					fmt.Printf("%s %s/%s\n", a.RuleID, a.ResourceType, a.ResourceName)
				}
				fmt.Println("PERSISTENT:")
				for _, a := range persistent {
					fmt.Printf("%s %s/%s\n", a.RuleID, a.ResourceType, a.ResourceName)
				}
				fmt.Println("RESOLVED:")
				for _, a := range resolved {
					fmt.Printf("%s %s/%s\n", a.RuleID, a.ResourceType, a.ResourceName)
				}
			}
		}

		// 保存本次快照（首次运行也要保存）
		now := Snapshot{
			CapturedAt:     time.Now(),
			Namespace:      *namespace,
			ClusterVersion: version,
			Findings:       allFinding,
		}
		if err := SaveSnapshot(*snapshot, now); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	//命中jsonFormat
	if *jsonFormat {
		var out any = allFinding
		if *snapshot != "" {
			out = struct {
				Findings   []diagnose.Finding `json:"findings"`
				Warnings   []string           `json:"warnings,omitempty"`
				Added      []diagnose.Finding `json:"added,omitempty"`
				Persistent []diagnose.Finding `json:"persistent,omitempty"`
				Resolved   []diagnose.Finding `json:"resolved,omitempty"`
			}{allFinding, warnings, added, persistent, resolved}
		}
		b, err := json.MarshalIndent(out, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Fprintln(os.Stdout, string(b))
		return exitCode
	}
	//Pod文本输出
	w := tabwriter.NewWriter(os.Stdout, 0, 8, 2, ' ', 0)
	fmt.Fprintln(w, "NAMESPACE\tNAME\tPHASE\tREADY\tRESTARTS\t")
	for _, pod := range pods.Items {
		ready, restarts := diagnose.SummarizeContainers(pod)
		fmt.Fprintf(w, "%s\t%s\t%s\t%d/%d\t%d\n", pod.Namespace, pod.Name, pod.Status.Phase, ready, len(pod.Spec.Containers), restarts)
	}
	//Node文本输出
	fmt.Fprintln(w, "NODE\tREADY")
	for _, node := range nodes.Items {
		status, found := diagnose.NodeReadyStatus(node)
		readyText := string(status)
		if !found {
			readyText = "Missing"
		}
		fmt.Fprintf(w, "%s\t%s\n", node.Name, readyText)

	}
	err = w.Flush()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	//pod的数量
	fmt.Printf("Pods: %d\n", len(pods.Items))

	//展示数据
	for _, record := range allFinding {
		if record.ResourceType == "Pod" {
			fmt.Printf("%s/%s %s %s %s %s %s %s %s\n", record.Namespace, record.ResourceType, record.ResourceName, record.ContainerName, record.Reason, record.Evidence, record.StateSource, record.RuleID, record.Severity)
		}
		if record.ResourceType == "Node" {
			fmt.Printf("%s/%s %s %s %s %s %s %s\n", record.ResourceType, record.ResourceName, record.Reason, record.StateSource, record.Evidence, record.Suggestion, record.RuleID, record.Severity)
		}
	}

	return exitCode

}

func main() {
	os.Exit(run())
	/*
		0 表示巡检完成且无异常。
		1 沿用为采集失败。
		3 表示巡检完成且发现异常。`2` 已由 Go 的参数解析用于参数错误。
	*/
}
