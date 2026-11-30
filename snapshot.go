package main

import (
	"encoding/json"
	"fmt"
	"k8s-inspector/internal/diagnose"
	"os"
	"time"
)

type Snapshot struct {
	CapturedAt     time.Time          `json:"captured_at"`
	Namespace      string             `json:"namespace"`
	ClusterVersion string             `json:"cluster_version"`
	Findings       []diagnose.Finding `json:"findings"`
}

func SaveSnapshot(path string, s Snapshot) error {
	snapshotJSON, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	saveErr := os.WriteFile(path, snapshotJSON, 0644)
	if saveErr != nil {
		return saveErr
	}
	return nil
}
func LoadSnapshot(path string) (Snapshot, error) {
	var s Snapshot
	b, readErr := os.ReadFile(path)
	if readErr != nil {
		return Snapshot{}, readErr
	}
	unmarshalErr := json.Unmarshal(b, &s)
	if unmarshalErr != nil {
		return s, unmarshalErr
	}
	return s, nil
}

func ScopeWarnings(prev Snapshot, namespace, clusterVersion string) []string {
	a := []string{}
	if prev.Namespace != namespace {
		a = append(a, fmt.Sprintf("namespace 不一致：上次 \"%s\"，本次 \"%s\"", prev.Namespace, namespace))
	}
	if prev.ClusterVersion != clusterVersion {
		a = append(a, fmt.Sprintf("ClusterVersion 不一致：上次\"%s\"，本次\"%s\"", prev.ClusterVersion, clusterVersion))
	}
	return a
}
