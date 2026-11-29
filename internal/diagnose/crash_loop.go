package diagnose

import corev1 "k8s.io/api/core/v1"

// 重启退避规则
func IsCrashLoopBackOff(status corev1.ContainerStatus) bool {
	if status.State.Waiting == nil {
		return false
	}
	if status.State.Waiting.Reason == "CrashLoopBackOff" {
		return true
	}
	return false
}
