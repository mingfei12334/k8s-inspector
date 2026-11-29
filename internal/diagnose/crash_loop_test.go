package diagnose

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestIsCrashLoopBackOff(t *testing.T) {
	cases := []struct {
		name   string
		status corev1.ContainerStatus
		want   bool
	}{
		{name: "test01", status: corev1.ContainerStatus{Name: "container01", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"}}}, want: true},
		{name: "test02", status: corev1.ContainerStatus{Name: "container02", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "ImagePullBackOff"}}}, want: false},
		{name: "test03", status: corev1.ContainerStatus{Name: "container03", State: corev1.ContainerState{Waiting: nil}}},
	}

	for _, tc := range cases {
		a := IsCrashLoopBackOff(tc.status)
		if a != tc.want {
			t.Fatal(tc.name, "want", tc.want, "got", a)
		}
	}

}
