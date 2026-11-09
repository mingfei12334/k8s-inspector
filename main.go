package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"text/tabwriter"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func run() int {
	namespace := flag.String("namespace", "cka-hpa", "Kubernetes namespace")
	kubeconfig := flag.String("kubeconfig", "", "kubeconfig 文件路径")
	timeout := flag.Duration("timeout", 5*time.Second, "Kubernetes API 请求时限")
	flag.Parse()

	if *namespace == "" {
		fmt.Fprintln(os.Stderr, "请通过 -namespace 设置命名空间")
		return 1
	}
	if *kubeconfig == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		*kubeconfig = filepath.Join(home, ".kube", "config")
		//fmt.Fprintln(os.Stderr, "请通过 -kubeconfig 提供配置文件路径")

	}
	if *timeout <= 0 {
		fmt.Fprintln(os.Stderr, "-timeout 必须大于 0，例如 5s")
		return 1
	}

	client, err := newKubeClient(*kubeconfig, *timeout)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	version, err := client.Discovery().ServerVersion()
	if err != nil {
		fmt.Fprintln(os.Stderr, fmt.Errorf("查询集群版本失败: %w", err))
		return 1
	}
	fmt.Println("Kubernetes version:", version.GitVersion)

	//

	//创建Pod 查询入口
	podsClient := client.CoreV1().Pods(*namespace)
	//设置查询最大时限，及超时取消
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	pods, err := podsClient.List(ctx, metav1.ListOptions{})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	//打印pod及数量

	w := tabwriter.NewWriter(os.Stdout, 0, 8, 2, ' ', 0)
	fmt.Fprintln(w, "NAMESPACE\tNAME\tPHASE\tREADY\tRESTARTS\t")
	//

	for _, pod := range pods.Items {
		ready, restarts := summarizeContainers(pod)
		fmt.Fprintf(w, "%s\t%s\t%s\t%d/%d\t%d\n", pod.Namespace, pod.Name, pod.Status.Phase, ready, len(pod.Spec.Containers), restarts)
	}
	err = w.Flush()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println(len(pods.Items))

	return 0
}

func summarizeContainers(pod corev1.Pod) (int, int64) {
	var ReadyContainers int
	var TotalRestartCount int64
	for _, container := range pod.Spec.Containers {
		for _, status := range pod.Status.ContainerStatuses {
			if container.Name == status.Name {
				TotalRestartCount += int64(status.RestartCount)
				if status.Ready == true {
					ReadyContainers++
				}
				break
			}
		}
	}
	return ReadyContainers, TotalRestartCount
}
func main() {
	os.Exit(run())
}
