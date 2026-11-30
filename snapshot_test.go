package main

import (
	"k8s-inspector/internal/diagnose"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestSnapshotRoundTrip(t *testing.T) {
	s := Snapshot{
		CapturedAt:     time.Now(),
		Namespace:      "ops",
		ClusterVersion: "v1.35.2",
		Findings: []diagnose.Finding{
			diagnose.Finding{
				Namespace:     "default",
				ResourceType:  "Pod",
				ResourceName:  "demo-c",
				ContainerName: "api",
				Reason:        "",
				StateSource:   "current",
				Evidence:      "msg A",
				Suggestion:    "suggestion A",
				RuleID:        diagnose.RuleIDOOMKilled,
				Severity:      diagnose.SeverityCritical,
			},
			diagnose.Finding{
				Namespace:     "default",
				ResourceType:  "Pod",
				ResourceName:  "demo-b",
				ContainerName: "api",
				Reason:        "",
				StateSource:   "current",
				Evidence:      "msg A",
				Suggestion:    "suggestion A",
				RuleID:        diagnose.RuleIDOOMKilled,
				Severity:      diagnose.SeverityCritical,
			},
		},
	}

	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := SaveSnapshot(path, s); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}

	got, err := LoadSnapshot(path)
	if err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}

	if !got.CapturedAt.Equal(s.CapturedAt) {
		t.Errorf("CapturedAt: got %v, want %v", got.CapturedAt, s.CapturedAt)
	}

	got.CapturedAt = time.Time{}
	s.CapturedAt = time.Time{}

	if !reflect.DeepEqual(got, s) {
		t.Errorf("LoadSnapshot: got %#v, want %#v", got, s)
	}
}

func TestScopeWarnings(t *testing.T) {
	cases := []struct {
		name          string
		prevNamespace string
		prevVersion   string
		nowNamespace  string
		nowVersion    string
		wantCount     int
		wantContains  []string
	}{
		{"namespace 不同", "cka-hpa", "v1.35.2", "default", "v1.35.2", 1, []string{"cka-hpa", "default"}},
		{"版本不同", "default", "v1.35.2", "default", "v1.35.9", 1, []string{"v1.35.2", "v1.35.9"}},
		{"完全一致", "default", "v1.35.2", "default", "v1.35.2", 0, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			prev := Snapshot{Namespace: c.prevNamespace, ClusterVersion: c.prevVersion}
			got := ScopeWarnings(prev, c.nowNamespace, c.nowVersion)
			if len(got) != c.wantCount {
				t.Fatalf("警告数量: got %d, want %d (%v)", len(got), c.wantCount, got)
			}
			if c.wantCount == 0 {
				return // 没警告，内容不用查；也避免后面取空切片
			}
			joined := strings.Join(got, "\n")
			for _, want := range c.wantContains {
				if !strings.Contains(joined, want) {
					t.Fatalf("警告 %q 应包含 %q", joined, want)
				}
			}

		})
	}
}
