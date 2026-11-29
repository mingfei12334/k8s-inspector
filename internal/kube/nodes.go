package kube

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func ListNodes(ctx context.Context, client *kubernetes.Clientset) (*corev1.NodeList, error) {
	nodeClient := client.CoreV1().Nodes()
	nodeList, err := nodeClient.List(ctx, metav1.ListOptions{})
	return nodeList, err
}
