package diagnose

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestImagePullFailureReason(t *testing.T) {
	cases := []struct {
		name   string
		status corev1.ContainerStatus
		want   string
	}{
		//{name: "test", want: "ImagePullBackOff", statuses: []corev1.ContainerStatus{{Name: "test", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "ImagePullBackOff", Message: "failed to pull image"}}}}},
		{name: "test01", want: "ImagePullBackOff", status: corev1.ContainerStatus{Name: "A-Container", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "ImagePullBackOff", Message: "failed to pull image"}}}},
		{name: "test02", want: "", status: corev1.ContainerStatus{Name: "B-Container", State: corev1.ContainerState{Waiting: nil}}},
		{name: "test02", want: "", status: corev1.ContainerStatus{Name: "C-Container", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "ContainerCreating", Message: "container creating"}}}},
		{name: "test03", want: "ErrImagePull", status: corev1.ContainerStatus{Name: "D-Container", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "ErrImagePull", Message: "There was an error while pulling the image"}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			reason := ImagePullFailureReason(c.status)
			if reason != c.want {
				t.Errorf("got %s, want %s", reason, c.want)
			}

		})
	}
}
