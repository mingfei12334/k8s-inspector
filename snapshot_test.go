package main

import (
	"k8s-inspector/internal/diagnose"
	"path/filepath"
	"reflect"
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
