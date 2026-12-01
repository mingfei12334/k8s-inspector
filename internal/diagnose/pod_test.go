package diagnose

import (
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestFindPodFindings(t *testing.T) {
	pod := corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "ops",
			Name:      "demo",
		},
		Status: corev1.PodStatus{

			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name: "sider",
					State: corev1.ContainerState{
						Waiting: nil,
					},
				},
				{
					Name: "woker",
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason: "CrashLoopBackOff",
						},
					},
				},
				{
					Name: "web",
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason: "ImagePullBackOff",
						},
					},
				},
				{
					Name: "api",
					State: corev1.ContainerState{
						Terminated: &corev1.ContainerStateTerminated{
							Reason:  "OOMKilled",
							Message: "OOMKilled",
						},
					},
				},
			},
		},
	}

	podFinding := FindPodFindings(pod, 5*time.Minute)
	if len(podFinding) != 3 {
		t.Fatalf("FindPodFindings returned %v instead of 3", len(podFinding))
	}
	// 每条诊断记录都必须带建议：缺建议等于让使用者自己猜怎么排查。
	for i, f := range podFinding {
		if f.Suggestion == "" {
			t.Fatalf("finding[%d] %s (rule %s) 缺少 Suggestion", i, f.Reason, f.RuleID)
		}
	}
	if podFinding[2].Evidence != "OOMKilled" {
		t.Fatalf("Evidence returned %v instead of OOMKilled", podFinding[2].Evidence)
	}
	if podFinding[0].Reason != "CrashLoopBackOff" || podFinding[0].ContainerName != "woker" || podFinding[0].ResourceName != "demo" || podFinding[0].Namespace != "ops" || podFinding[0].ResourceType != "Pod" || podFinding[0].RuleID != "POD-003" || podFinding[0].Severity != "critical" {
		t.Fatalf("test faild%v", podFinding[0])
	}
	if podFinding[1].Reason != "ImagePullBackOff" || podFinding[1].ContainerName != "web" || podFinding[1].Namespace != "ops" || podFinding[1].ResourceName != "demo" || podFinding[1].ResourceType != "Pod" || podFinding[1].RuleID != "POD-001" || podFinding[1].Severity != "warning" {
		t.Fatalf("test faild%v", podFinding[1])
	}
	if podFinding[2].ContainerName != "api" || podFinding[2].Namespace != "ops" || podFinding[2].ResourceName != "demo" || podFinding[2].Reason != "OOMKilled" || podFinding[2].ResourceType != "Pod" || podFinding[2].RuleID != "POD-004" || podFinding[2].Severity != "critical" {
		t.Fatalf("test faild%v", podFinding[2])
	}

}
func TestFindPodFindingsNoFindings(t *testing.T) {
	pod := corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "ops",
			Name:      "demo",
		},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name: "sider",
					State: corev1.ContainerState{
						Waiting: nil,
					},
				},
				{
					Name: "web",
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason: "ContainerCreating",
						},
					},
				},
			},
		},
	}
	if len(FindPodFindings(pod, 5*time.Minute)) != 0 {
		t.Fatalf("FindPodFindings returned %v instead of 0", len(FindPodFindings(pod, 5*time.Minute)))
	}

}
func TestFindPodFindingsCurrentAndHistory(t *testing.T) {
	pod := corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "ops",
			Name:      "demo",
		},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name: "api",
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason: "CrashLoopBackOff",
						},
					},
					LastTerminationState: corev1.ContainerState{
						Terminated: &corev1.ContainerStateTerminated{
							Reason:  "OOMKilled",
							Message: "OOMKilled",
						},
					},
				},
			},
		},
	}
	if len(FindPodFindings(pod, 5*time.Minute)) != 2 {
		t.Fatalf("FindPodFindings returned %v instead of 2", len(FindPodFindings(pod, 5*time.Minute)))
	}
	finding := FindPodFindings(pod, 5*time.Minute)
	if finding[1].Evidence != "OOMKilled" {
		t.Fatalf("FindPodFindings returned %v instead of OOMKilled", finding[1])
	}
	if finding[0].ContainerName != "api" || finding[0].Namespace != "ops" || finding[0].ResourceName != "demo" || finding[0].Reason != "CrashLoopBackOff" || finding[0].StateSource != "current" || finding[0].ResourceType != "Pod" || finding[0].RuleID != "POD-003" || finding[0].Severity != "critical" {
		t.Fatalf("test faild%v", finding[0])
	}
	if finding[1].ContainerName != "api" || finding[1].Namespace != "ops" || finding[1].ResourceName != "demo" || finding[1].Reason != "OOMKilled" || finding[1].StateSource != "last_termination" || finding[1].ResourceType != "Pod" || finding[1].RuleID != "POD-004" || finding[1].Severity != "critical" {
		t.Fatalf("test faild%v", finding[1])
	}

}

func TestFindPodFindingsHistoryOnly(t *testing.T) {
	pod := corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "ops",
			Name:      "demo",
		},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name: "api",
					State: corev1.ContainerState{
						Running: &corev1.ContainerStateRunning{
							StartedAt: metav1.Time{
								Time: time.Now(),
							},
						},
					},
					LastTerminationState: corev1.ContainerState{
						Terminated: &corev1.ContainerStateTerminated{
							Reason: "OOMKilled",
						},
					},
				},
			},
		},
	}
	if len(FindPodFindings(pod, 5*time.Minute)) != 1 {
		t.Fatalf("FindPodFindings returned %v instead of 1", len(FindPodFindings(pod, 5*time.Minute)))
	}
	finding := FindPodFindings(pod, 5*time.Minute)
	if finding[0].ContainerName != "api" || finding[0].Namespace != "ops" || finding[0].ResourceName != "demo" || finding[0].Reason != "OOMKilled" || finding[0].StateSource != "last_termination" || finding[0].ResourceType != "Pod" || finding[0].RuleID != "POD-004" || finding[0].Severity != "critical" {
		t.Fatalf("test faild%v", finding[0])
	}
}
func TestFindPodFindingsPodReady(t *testing.T) {
	pod := corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "ops",
			Name:      "demo",
		},
		Status: corev1.PodStatus{
			Conditions: []corev1.PodCondition{
				corev1.PodCondition{Type: corev1.PodReady, Status: corev1.ConditionFalse, Reason: "ContainersNotReady",
					Message: "containers with unready status: [web]"},
			},
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name: "api",
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason: "CrashLoopBackOff",
						},
					},
					LastTerminationState: corev1.ContainerState{
						Terminated: &corev1.ContainerStateTerminated{
							Reason:  "OOMKilled",
							Message: "OOMKilled",
						},
					},
				},
			},
		},
	}
	findings := FindPodFindings(pod, 5*time.Minute)
	foundPodNotReady := false

	for _, finding := range findings {
		if finding.Reason != "PodNotReady" {
			continue
		}

		foundPodNotReady = true
		if finding.Evidence != "containers with unready status: [web]" ||
			finding.Suggestion != "检查容器 Ready 状态、readinessProbe 配置和 Pod Events" ||
			finding.RuleID != "POD-005" || finding.Severity != "warning" {
			t.Fatalf("unexpected PodNotReady finding: %+v", finding)
		}
	}

	if !foundPodNotReady {
		t.Fatal("PodNotReady finding was not returned")
	}

}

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
			ready, Restart := SummarizeContainers(pod)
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
