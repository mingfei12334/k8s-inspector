package diagnose

import (
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestIsPodPendingTooLong(t *testing.T) {

	now := time.Date(2026, time.November, 26, 12, 0, 0, 0, time.UTC)
	createdAt := now.Add(-6 * time.Minute)
	pod := corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:              "pod-1",
			Namespace:         "default",
			CreationTimestamp: metav1.NewTime(createdAt),
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodPending,
		},
	}

	JudgeMent := IsPodPendingTooLong(pod, now, 5*time.Minute)
	if !JudgeMent {
		t.Errorf("JudgeMent should be true")
	}
}
func TestIsPodPendingTooLong01(t *testing.T) {

	now := time.Date(2026, time.November, 26, 12, 0, 0, 0, time.UTC)
	createdAt := now.Add(-5 * time.Minute)
	pod := corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:              "pod-1",
			Namespace:         "default",
			CreationTimestamp: metav1.NewTime(createdAt),
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodPending,
		},
	}

	JudgeMent := IsPodPendingTooLong(pod, now, 5*time.Minute)
	if !JudgeMent {
		t.Errorf("JudgeMent should be true")
	}
}
func TestIsPodPendingTooLong02(t *testing.T) {

	now := time.Date(2026, time.November, 26, 12, 0, 0, 0, time.UTC)
	createdAt := now.Add(-6 * time.Minute)
	pod := corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:              "pod-1",
			Namespace:         "default",
			CreationTimestamp: metav1.NewTime(createdAt),
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
		},
	}

	JudgeMent := IsPodPendingTooLong(pod, now, 5*time.Minute)
	if JudgeMent {
		t.Errorf("JudgeMent should be false")
	}
}
func TestIsPodPendingTooLong03(t *testing.T) {

	now := time.Date(2026, time.November, 26, 12, 0, 0, 0, time.UTC)
	pod := corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "pod-1",
			Namespace: "default",
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodPending,
		},
	}

	JudgeMent := IsPodPendingTooLong(pod, now, 5*time.Minute)
	if JudgeMent {
		t.Errorf("JudgeMent should be False")
	}
}
func TestIsPodPendingTooLong04(t *testing.T) {

	now := time.Date(2026, time.November, 26, 12, 0, 0, 0, time.UTC)
	createdAt := now.Add(-4 * time.Minute)
	pod := corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:              "pod-1",
			Namespace:         "default",
			CreationTimestamp: metav1.NewTime(createdAt),
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodPending,
		},
	}

	JudgeMent := IsPodPendingTooLong(pod, now, 5*time.Minute)
	if JudgeMent {
		t.Errorf("JudgeMent should be False")
	}
}
func TestIsPodFindingPendingTooLong(t *testing.T) {

	now := time.Now()
	createdAt := now.Add(-6 * time.Minute)
	pod := corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:              "pod-1",
			Namespace:         "default",
			CreationTimestamp: metav1.NewTime(createdAt),
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodPending,
		},
	}
	findings := FindPodFindings(pod, 5*time.Minute)
	if len(findings) != 1 {
		t.Fatalf("len(findings) = %d, want 1", len(findings))
	}

	want := Finding{
		Namespace:    "default",
		ResourceType: "Pod",
		ResourceName: "pod-1",
		Reason:       "PodPendingTooLong",
		StateSource:  "current",
		Suggestion:   "检查 Pod Events 和 PodScheduled 条件；核对调度约束、节点资源与 PVC 绑定。",
		RuleID:       RuleIDPendingTooLong,
		Severity:     SeverityWarning,
	}

	got := findings[0]
	if got.Evidence == "" {
		t.Fatal("Evidence should not be empty")
	}

	gotForCompare := got
	gotForCompare.Evidence = ""
	if gotForCompare != want {
		t.Fatalf("Finding = %+v, want %+v", gotForCompare, want)
	}
}
