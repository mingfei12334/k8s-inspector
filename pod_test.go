package main

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestCountReadyContainers(t *testing.T) {
	cases := []struct {
		name        string
		statuses    []corev1.ContainerStatus
		want        int
		wantRestart int64
	}{
		{name: "empty", statuses: nil, want: 0},
		{name: "test_ready", statuses: []corev1.ContainerStatus{{Name: "api", Ready: true}}, want: 1},
		{name: "test_undeclared", statuses: []corev1.ContainerStatus{{Name: "api", Ready: false}, {Name: "old-container", Ready: true}}, want: 0},
		{name: "test_restart", statuses: []corev1.ContainerStatus{{Name: "api", Ready: false, RestartCount: 3}, {Name: "metrics", Ready: true, RestartCount: 2}, {Name: "old-container", Ready: true, RestartCount: 9}}, want: 1, wantRestart: 5},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			pod := corev1.Pod{
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{Name: "api"},
						{Name: "metrics"},
					},
				},
				Status: corev1.PodStatus{
					ContainerStatuses: c.statuses,
				},
			}
			ready, Restart := summarizeContainers(pod)
			//ReadyContainer := countReadyContainers(pod)
			if ready != c.want {
				//t.Errorf("Expected ReadyContainer to be %d, was %d", c.want, ReadyContainer)
				t.Errorf("%s: got %d, want %d", c.name, ready, c.want)
			}
			if Restart != c.wantRestart {
				t.Errorf("%s: got %d, want %d", c.name, Restart, c.wantRestart)
			}
		})
	}
}
