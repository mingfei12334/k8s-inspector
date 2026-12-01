package diagnose

import "testing"

// realImagePullWaitingMessage 是在 VMware 集群上 observed 的真实 kubelet 消息
// （imagepull-demo，镜像 busybox:definitely-not-a-tag）。用它做 fixture，
// 保证压缩逻辑针对真实数据而不是手写的理想格式。
const realImagePullWaitingMessage = `Back-off pulling image "busybox:definitely-not-a-tag": ErrImagePull: failed to pull and unpack image "docker.io/library/busybox:definitely-not-a-tag": failed to resolve reference "docker.io/library/busybox:definitely-not-a-tag": docker.io/library/busybox:definitely-not-a-tag: not found`

func TestCompactWaitingMessage(t *testing.T) {
	cases := []struct {
		name string
		msg  string
		want string
	}{
		{
			name: "真实长消息压成首段与根因",
			msg:  realImagePullWaitingMessage,
			want: `Back-off pulling image "busybox:definitely-not-a-tag": …: not found`,
		},
		{
			name: "单段消息原样返回",
			msg:  `Back-off pulling image "x"`,
			want: `Back-off pulling image "x"`,
		},
		{
			name: "两段消息原样返回",
			msg:  "Back-off pulling image: retrying",
			want: "Back-off pulling image: retrying",
		},
		{
			name: "空字符串返回空",
			msg:  "",
			want: "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := CompactWaitingMessage(c.msg)
			if got != c.want {
				t.Fatalf("CompactWaitingMessage(%q) = %q, want %q", c.msg, got, c.want)
			}
			// 需要压缩的用例必须真的变短，避免实现退化成原样返回却仍然通过。
			if c.want != c.msg && len(got) >= len(c.msg) {
				t.Fatalf("压缩后长度 %d 未小于原始长度 %d", len(got), len(c.msg))
			}
		})
	}
}