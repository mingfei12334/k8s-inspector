package diagnose

import "strings"

// 因为status.State.Waiting.Message的信息很长，所以特地做这个函数来解决观感问题
func CompactWaitingMessage(msg string) string {
	parts := strings.Split(msg, ": ")
	if len(parts) <= 2 {
		return msg
	}
	return parts[0] + ": …: " + parts[len(parts)-1]
}
