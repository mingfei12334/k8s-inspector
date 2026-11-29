package diagnose

import corev1 "k8s.io/api/core/v1"

// 镜像拉取规则
func ImagePullFailureReason(status corev1.ContainerStatus) string {
	if status.State.Waiting == nil || status.State.Waiting.Reason == "" {
		return ""
	}
	switch STATUS := status.State.Waiting; {
	case STATUS.Reason == "ImagePullBackOff":
		return "ImagePullBackOff"
	case STATUS.Reason == "ErrImagePull":
		return "ErrImagePull"
	default:
		return ""

	}
}
