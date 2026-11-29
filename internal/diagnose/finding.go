package diagnose

import "strings"

type Finding struct {
	Namespace     string `json:"namespace,omitempty"`
	ResourceType  string `json:"resource_type"`
	ResourceName  string `json:"resource_name"`
	ContainerName string `json:"container,omitempty"`
	Reason        string `json:"reason"`
	StateSource   string `json:"state_source"`
	Evidence      string `json:"evidence,omitempty"`
	Suggestion    string `json:"suggestion,omitempty"`
	RuleID        string `json:"rule_id"`
	Severity      string `json:"severity"`
}

func (f Finding) Key() string {
	k := strings.Join([]string{f.RuleID, f.ResourceType, f.Namespace, f.ResourceName, f.ContainerName, f.StateSource}, "|")
	return k
}

func CompareFindings(prev, now []Finding) (added, persistent, resolved []Finding) {
	prevMap := make(map[string]Finding)
	nowMap := make(map[string]Finding)

	for _, n := range now {
		nowMap[n.Key()] = n
	}
	for _, p := range prev {
		prevMap[p.Key()] = p
	}

	for _, n := range now {
		if _, ok := prevMap[n.Key()]; ok {
			persistent = append(persistent, n)
		} else {
			added = append(added, n)
		}
	}

	for _, p := range prev {
		if _, ok := nowMap[p.Key()]; !ok {
			resolved = append(resolved, p)
		}
	}
	return added, persistent, resolved
}
