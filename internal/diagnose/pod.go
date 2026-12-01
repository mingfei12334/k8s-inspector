package diagnose

import (
	"time"

	corev1 "k8s.io/api/core/v1"
)

// 遍历 Pod 的容器状态，组合规则并生成结果。
func FindPodFindings(pod corev1.Pod, threshold time.Duration) []Finding {
	a := make([]Finding, 0)
	for _, status := range pod.Status.ContainerStatuses {
		tmp := ImagePullFailureReason(status)
		statesource := "current"
		CrashLoopBackOffJudgment := IsCrashLoopBackOff(status)
		if CrashLoopBackOffJudgment {
			tmp = "CrashLoopBackOff"
		}
		OOMKilledJudgment := IsOOMKilled(status)
		evidence := ""
		if status.State.Waiting != nil {
			evidence = CompactWaitingMessage(status.State.Waiting.Message)
		}
		if OOMKilledJudgment {
			tmp = "OOMKilled"
			evidence = status.State.Terminated.Message
		}
		switch tmp {
		case "ImagePullBackOff":
			a = append(a, Finding{
				Namespace:     pod.Namespace,
				ResourceType:  "Pod",
				ResourceName:  pod.Name,
				Evidence:      evidence,
				ContainerName: status.Name,
				Reason:        tmp,
				StateSource:   statesource,
				Suggestion:    "检查镜像名与 tag 是否存在、imagePullSecrets 凭据以及节点到镜像仓库的网络连通性。",
				RuleID:        RuleIDImagePullBackOff,
				Severity:      SeverityWarning,
			})
		case "CrashLoopBackOff":
			a = append(a, Finding{
				Namespace:     pod.Namespace,
				ResourceType:  "Pod",
				ResourceName:  pod.Name,
				Evidence:      evidence,
				ContainerName: status.Name,
				Reason:        tmp,
				StateSource:   statesource,
				Suggestion:    "查看 kubectl logs --previous 与容器退出码，定位容器启动即退出的原因。",
				RuleID:        RuleIDCrashLoopBackOff,
				Severity:      SeverityCritical,
			})
		case "OOMKilled":
			a = append(a, Finding{
				Namespace:     pod.Namespace,
				ResourceType:  "Pod",
				ResourceName:  pod.Name,
				Evidence:      evidence,
				ContainerName: status.Name,
				Reason:        tmp,
				StateSource:   statesource,
				Suggestion:    "核对容器 memory limits/requests 与退出码 137，结合监控曲线判断是内存泄漏还是瞬时峰值：临时调高 limit 止血，根本修复泄漏或降低峰值。",
				RuleID:        RuleIDOOMKilled,
				Severity:      SeverityCritical,
			})
		case "ErrImagePull":
			a = append(a, Finding{
				Namespace:     pod.Namespace,
				ResourceType:  "Pod",
				ResourceName:  pod.Name,
				Evidence:      evidence,
				ContainerName: status.Name,
				Reason:        tmp,
				StateSource:   statesource,
				Suggestion:    "检查镜像名与 tag 是否存在、imagePullSecrets 凭据以及节点到镜像仓库的网络连通性。",
				RuleID:        RuleIDErrImagePull,
				Severity:      SeverityWarning,
			})

		}

		if WasLastTerminationOOMKilled(status) {
			statesource = "last_termination"
			tmp = "OOMKilled"
			evidence = status.LastTerminationState.Terminated.Message
			a = append(a, Finding{
				Namespace:     pod.Namespace,
				ResourceType:  "Pod",
				ResourceName:  pod.Name,
				Evidence:      evidence,
				ContainerName: status.Name,
				Reason:        tmp,
				StateSource:   statesource,
				Suggestion:    "核对容器 memory limits/requests 与退出码 137，结合监控曲线判断是内存泄漏还是瞬时峰值：临时调高 limit 止血，根本修复泄漏或降低峰值。",
				RuleID:        RuleIDOOMKilled,
				Severity:      SeverityCritical,
			})

		}
	}
	for _, condition := range pod.Status.Conditions {
		if condition.Type == corev1.PodReady &&
			condition.Status == corev1.ConditionFalse {
			a = append(a, Finding{
				Namespace:    pod.Namespace,
				ResourceType: "Pod",
				ResourceName: pod.Name,
				Reason:       "PodNotReady",
				StateSource:  "current",
				Evidence:     condition.Message,
				Suggestion:   "检查容器 Ready 状态、readinessProbe 配置和 Pod Events",
				RuleID:       RuleIDPodNotReady,
				Severity:     SeverityWarning,
			})
		}
	}

	now := time.Now()
	Threshold := threshold
	JudgeMent := IsPodPendingTooLong(pod, now, Threshold)
	age := now.Sub(pod.CreationTimestamp.Time)
	evidence := "phase=" + string(pod.Status.Phase) + "; pending_for=" + age.Round(time.Second).String()
	if JudgeMent {
		a = append(a, Finding{
			Namespace:    pod.Namespace,
			ResourceType: "Pod",
			ResourceName: pod.Name,
			Reason:       "PodPendingTooLong",
			StateSource:  "current",
			Evidence:     evidence,
			Suggestion:   "检查 Pod Events 和 PodScheduled 条件；核对调度约束、节点资源与 PVC 绑定。",
			RuleID:       RuleIDPendingTooLong,
			Severity:     SeverityWarning,
		})
	}

	return a
}

// 统计数量
func SummarizeContainers(pod corev1.Pod) (int, int64) {
	var ReadyContainers int
	var TotalRestartCount int64
	for _, container := range pod.Spec.Containers {
		for _, status := range pod.Status.ContainerStatuses {
			if container.Name == status.Name {
				TotalRestartCount += int64(status.RestartCount)
				if status.Ready == true {
					ReadyContainers++
				}
				break
			}
		}
	}
	return ReadyContainers, TotalRestartCount
}
