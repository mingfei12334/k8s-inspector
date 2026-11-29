package diagnose

import corev1 "k8s.io/api/core/v1"

func IsOOMKilled(status corev1.ContainerStatus) bool {
	if status.State.Terminated != nil && status.State.Terminated.Reason == "OOMKilled" {
		return true
	}
	return false
}

func WasLastTerminationOOMKilled(status corev1.ContainerStatus) bool {
	if status.LastTerminationState.Terminated != nil && status.LastTerminationState.Terminated.Reason == "OOMKilled" {
		return true
	}
	return false
}
