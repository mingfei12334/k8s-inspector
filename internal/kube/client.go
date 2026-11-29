package kube

import (
	"fmt"
	"time"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

// 第一题：读取 kubeconfig，设置请求时限，再创建 Kubernetes 客户端。
func NewKubeClient(kubeconfig string, timeout time.Duration) (*kubernetes.Clientset, error) {

	//读取kubeconfig文件，把连接信息整理成 Go 能使用的配置
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		return nil, fmt.Errorf("加载 kubeconfig 失败%w", err)
	}
	//config.Timeout 设为函数参数 timeout
	config.Timeout = timeout
	//kubernetes 包提供的 NewForConfig 创建客户端,传入的是你已经得到的 config，返回的是客户端指针和错误.
	//这个客户端提供查询 Pod、Node 等资源的方法，后续调用查询方法时才会访问集群。
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("创建 Kubernetes 客户端失败%w", err)
	}
	return clientset, nil
}
func ClusterVersion(client *kubernetes.Clientset) (string, error) {
	version, err := client.Discovery().ServerVersion()
	if err != nil {
		return "", err
	}
	return version.String(), err
}
