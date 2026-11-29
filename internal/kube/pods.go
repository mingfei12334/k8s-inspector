package kube

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func ListPods(ctx context.Context, client *kubernetes.Clientset, namespace string) (*corev1.PodList, error) {
	//创建Pod 查询入口
	podsClient := client.CoreV1().Pods(namespace)
	pods, err := podsClient.List(ctx, metav1.ListOptions{})
	return pods, err


}
