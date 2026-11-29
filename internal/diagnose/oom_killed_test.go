package diagnose

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestIsOOMKilled(t *testing.T) {
	cases := []struct {
		name   string
		status corev1.ContainerStatus
		want   bool
	}{
		{name: "test01", status: corev1.ContainerStatus{Name: "container01", State: corev1.ContainerState{}, LastTerminationState: corev1.ContainerState{Terminated: nil}}, want: false},
		{name: "test05", status: corev1.ContainerStatus{Name: "container05", State: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{Reason: "Completed"}}, LastTerminationState: corev1.ContainerState{Terminated: nil}}, want: false},
		{name: "test02", status: corev1.ContainerStatus{Name: "container02", State: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{Reason: "OOMKilled"}}, LastTerminationState: corev1.ContainerState{Terminated: nil}}, want: true},
		{name: "test03", status: corev1.ContainerStatus{Name: "container03", State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}, LastTerminationState: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{Reason: "OOMKilled"}}}, want: false},
		{name: "test04", status: corev1.ContainerStatus{Name: "container04", State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}, LastTerminationState: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{Reason: "Completed"}}}, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			A := IsOOMKilled(tc.status)
			if A != tc.want {
				t.Errorf("IsOOMKilled(%v) = %v, want %v", tc.status, A, tc.want)
			}
		})
	}
}

func TestWasLastTerminationOOMKilled(t *testing.T) {
	cases := []struct {
		name   string
		status corev1.ContainerStatus
		want   bool
	}{
		{name: "test01", status: corev1.ContainerStatus{Name: "container01", State: corev1.ContainerState{}, LastTerminationState: corev1.ContainerState{Terminated: nil}}, want: false},
		{name: "test02", status: corev1.ContainerStatus{Name: "container02", State: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{Reason: "OOMKilled"}}, LastTerminationState: corev1.ContainerState{Terminated: nil}}, want: false},
		{name: "test03", status: corev1.ContainerStatus{Name: "container03", State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}, LastTerminationState: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{Reason: "OOMKilled"}}}, want: true},
		{name: "test04", status: corev1.ContainerStatus{Name: "container04", State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}, LastTerminationState: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{Reason: "Completed"}}}, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			B := WasLastTerminationOOMKilled(tc.status)
			if B != tc.want {
				t.Errorf("WasLastTerminationOOMKilled() = %v, want %v", B, tc.want)
			}
		})
	}
}
