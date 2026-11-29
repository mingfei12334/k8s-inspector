package diagnose

import "testing"

func TestFinding_KeySameKey(t *testing.T) {
	base := Finding{
		Namespace:     "default",
		ResourceType:  "Pod",
		ResourceName:  "test-pod",
		ContainerName: "api",
		Reason:        "",
		StateSource:   "current",
		Evidence:      "msg A",
		Suggestion:    "suggestion A",
		RuleID:        RuleIDOOMKilled,
		Severity:      SeverityWarning,
	}
	changed := Finding{
		Namespace:     "default",
		ResourceType:  "Pod",
		ResourceName:  "test-pod",
		ContainerName: "api",
		Reason:        "",
		StateSource:   "current",
		Evidence:      "msg B",
		Suggestion:    "suggestion B",
		RuleID:        RuleIDOOMKilled,
		Severity:      SeverityWarning,
	}
	if base.Key() != changed.Key() {
		t.Fatalf("Key() =%q, want %q", base.Key(), changed.Key()) //%q 会给字符串加引号，空字段也看得清，
	}
}
func TestFinding_KeyDifferentState_Source(t *testing.T) {
	base := Finding{
		Namespace:     "default",
		ResourceType:  "Pod",
		ResourceName:  "test-pod",
		ContainerName: "api",
		Reason:        "",
		StateSource:   "current",
		Evidence:      "msg A",
		Suggestion:    "suggestion A",
		RuleID:        RuleIDOOMKilled,
		Severity:      SeverityWarning,
	}
	changed := Finding{
		Namespace:     "default",
		ResourceType:  "Pod",
		ResourceName:  "test-pod",
		ContainerName: "api",
		Reason:        "",
		StateSource:   "last_termination",
		Evidence:      "msg A",
		Suggestion:    "suggestion A",
		RuleID:        RuleIDOOMKilled,
		Severity:      SeverityWarning,
	}
	if base.Key() == changed.Key() {
		t.Fatalf("Key() =%q, no match %q", base.Key(), changed.Key()) //%q 会给字符串加引号，空字段也看得清，
	}
}
func TestFinding_KeyDifferentContainer(t *testing.T) {
	base := Finding{
		Namespace:     "default",
		ResourceType:  "Pod",
		ResourceName:  "test-pod",
		ContainerName: "api",
		Reason:        "",
		StateSource:   "current",
		Evidence:      "msg A",
		Suggestion:    "suggestion A",
		RuleID:        RuleIDOOMKilled,
		Severity:      SeverityWarning,
	}
	changed := Finding{
		Namespace:     "default",
		ResourceType:  "Pod",
		ResourceName:  "test-pod",
		ContainerName: "sidecar",
		Reason:        "",
		StateSource:   "current",
		Evidence:      "msg A",
		Suggestion:    "suggestion A",
		RuleID:        RuleIDOOMKilled,
		Severity:      SeverityWarning,
	}
	if base.Key() == changed.Key() {
		t.Fatalf("Key() =%q, no match %q", base.Key(), changed.Key()) //%q 会给字符串加引号，空字段也看得清，
	}
}

// -------------------------------------------------------------------------------
func TestCompareFindings(t *testing.T) {
	A := Finding{
		Namespace:     "default",
		ResourceType:  "Pod",
		ResourceName:  "demo-a",
		ContainerName: "api",
		Reason:        "",
		StateSource:   "current",
		Evidence:      "msg A",
		Suggestion:    "suggestion A",
		RuleID:        RuleIDOOMKilled,
		Severity:      SeverityWarning,
	}
	B := Finding{
		Namespace:     "default",
		ResourceType:  "Pod",
		ResourceName:  "demo-b",
		ContainerName: "api",
		Reason:        "",
		StateSource:   "current",
		Evidence:      "msg A",
		Suggestion:    "suggestion A",
		RuleID:        RuleIDOOMKilled,
		Severity:      SeverityWarning,
	}
	C := Finding{
		Namespace:     "default",
		ResourceType:  "Pod",
		ResourceName:  "demo-c",
		ContainerName: "api",
		Reason:        "",
		StateSource:   "current",
		Evidence:      "msg A",
		Suggestion:    "suggestion A",
		RuleID:        RuleIDOOMKilled,
		Severity:      SeverityWarning,
	}
	prev := make([]Finding, 0)
	prev = append(prev, A, B)
	now := make([]Finding, 0)
	now = append(now, B, C)

	added, persistent, resolved := CompareFindings(prev, now)
	if len(added) != 1 {
		t.Fatalf("len(added) = %d, want 1", len(added))
	}
	if added[0].Key() != C.Key() {
		t.Fatalf("added[0].Key() = %q, want %q", added[0].Key(), C.Key())
	}
	if len(persistent) != 1 {
		t.Fatalf("len(persistent) = %d, want 1", len(persistent))
	}
	if persistent[0].Key() != B.Key() {
		t.Fatalf("persistent[0].Key() = %q, want %q", persistent[0].Key(), B.Key())
	}
	if len(resolved) != 1 {
		t.Fatalf("len(resolved) = %d, want 1", len(resolved))
	}
	if resolved[0].Key() != A.Key() {
		t.Fatalf("resolved[0].Key() = %q, want %q", resolved[0].Key(), A.Key())
	}
}
