package diagnose

const (
	// 严重级别
	SeverityCritical = "critical"
	SeverityWarning  = "warning"

	// Pod 规则编号
	RuleIDImagePullBackOff = "POD-001"
	RuleIDErrImagePull     = "POD-002"
	RuleIDCrashLoopBackOff = "POD-003"
	RuleIDOOMKilled        = "POD-004"
	RuleIDPodNotReady      = "POD-005"
	RuleIDPendingTooLong   = "POD-006"


	// Node 规则编号
	RuleIDNodeNotReady       = "NODE-001"
	RuleIDNodeReadyUnknown   = "NODE-002"
	RuleIDConditionMissing   = "NODE-003"
	RuleIDDiskPressure       = "NODE-004"
	RuleIDMemoryPressure     = "NODE-005"
	RuleIDPIDPressure        = "NODE-006"
	RuleIDNetworkUnavailable = "NODE-007"

)
