package diagnose

import (
	"time"

	corev1 "k8s.io/api/core/v1"
)

// 它接收 Pod、当前时间和阈值，
func IsPodPendingTooLong(pod corev1.Pod, now time.Time, threshold time.Duration) bool {
	result := false
	if pod.Status.Phase != corev1.PodPending ||
		pod.CreationTimestamp.Time.IsZero() {
		return result
	}
	age := now.Sub(pod.CreationTimestamp.Time)
	if age >= threshold {
		result = true
		return result
	}
	return result
}
