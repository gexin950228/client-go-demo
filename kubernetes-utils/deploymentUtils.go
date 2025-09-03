package kubernetes_utils

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"text/tabwriter"
	"time"

	"gopkg.in/ini.v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

type PodInfo struct {
	Name      string
	Namespace string
	CreatedAt time.Time
	Status    string
	IP        string
	Node      string
}

// GetDeploymentsByNamespace 获取指定命名空间下的所有deployment
func GetClientSet(mainConfig, namespace string) *kubernetes.Clientset {
	fmt.Println("mainConfig:", mainConfig)
	cfg, err := ini.Load(mainConfig)
	if err != nil {
		fmt.Println("加载配置文件失败:", err)
		fmt.Println(err)
	}
	k8sSection := cfg.Section("k8s")
	k8sServer := k8sSection.Key("k8s-server").String()
	fmt.Println("k8sServer:", k8sServer)
	// kubeconfigPath := k8sSection.Key("configFile").String()
	caCertPath := "config\\ca.crt"
	kubeConfigPath := k8sSection.Key("configFile").String()
	k8sServerUrl := k8sSection.Key("k8s-server").String()
	if err != nil {
		fmt.Println("获取apiServer失败:", err)
		return nil
	}
	pwd, _ := os.Getwd()
	kubeConfigPath = filepath.Join(pwd, kubeConfigPath)
	caCertPath = filepath.Join(pwd, caCertPath)
	absCa, _ := filepath.Abs(caCertPath)
	_, err = os.Stat(kubeConfigPath)
	if os.IsNotExist(err) {
		fmt.Println("kubeconfig文件不存在")
	}
	// 加载kubeconfig
	config, err := clientcmd.BuildConfigFromFlags(k8sServerUrl, mainConfig)
	if err != nil {
		fmt.Println("加载kubeconfig文件失败:", err)
		return nil
	}

	// 创建Kubernetes客户端
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		fmt.Println("创建Kubernetes客户端失败:", err)
		return nil
	}
	caCert, err := os.ReadFile(absCa)
	if err != nil {
		fmt.Println("读取CA证书失败:", err)
		return nil
	}
	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM(caCert)
	tlsConfig := tls.Config{
		RootCAs: caCertPool,
	}
	config.WrapTransport = func(rt http.RoundTripper) http.RoundTripper {
		return &http.Transport{
			TLSClientConfig: &tlsConfig,
		}
	}
	return clientset
}

func ListDeployments(mc, namespace string) []string {
	clientSet := GetClientSet(mc, namespace)
	deployments, err := clientSet.AppsV1().Deployments(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		fmt.Println("获取deployment列表失败:", err)
		return nil
	}

	// 提取deployment名称
	var deploymentNames []string
	for _, deploy := range deployments.Items {
		deploymentNames = append(deploymentNames, deploy.Name)
	}
	return deploymentNames
}

func GetPodList(mc string, deployment, namespace string) ([]string, error) {
	// 获取 clientset
	clientset := GetClientSet(mc, namespace)
	if clientset == nil {
		return nil, fmt.Errorf("failed to create kubernetes client")
	}
	// 获取 deployment
	deploy, err := clientset.AppsV1().Deployments(namespace).Get(context.TODO(), deployment, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get deployment: %v", err)
	}
	// 获取 deployment 的标签选择器
	labelSelector := metav1.LabelSelector{
		MatchLabels: deploy.Spec.Selector.MatchLabels,
	}
	// 使用标签选择器列出 pods
	pods, err := clientset.CoreV1().Pods(namespace).List(context.TODO(), metav1.ListOptions{
		LabelSelector: metav1.FormatLabelSelector(&labelSelector),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list pods: %v", err)
	}
	// 提取 pod 名称
	var podNames []string
	for _, pod := range pods.Items {
		podNames = append(podNames, pod.Name)
	}

	return podNames, nil
}

// GetDeploymentPodsSortedByCreationTime 获取指定deployment的所有pod并按创建时间排序
func GetDeploymentPodsSortedByCreationTime(mc string, deployment, namespace string) ([]PodInfo, error) {
	// 获取 clientset
	clientset := GetClientSet(mc, namespace)
	if clientset == nil {
		return nil, fmt.Errorf("failed to create kubernetes client")
	}

	// 获取 deployment
	deploy, err := clientset.AppsV1().Deployments(namespace).Get(context.TODO(), deployment, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get deployment: %v", err)
	}

	// 获取 deployment 的标签选择器
	labelSelector := metav1.LabelSelector{
		MatchLabels: deploy.Spec.Selector.MatchLabels,
	}

	// 使用标签选择器列出 pods
	pods, err := clientset.CoreV1().Pods(namespace).List(context.TODO(), metav1.ListOptions{
		LabelSelector: metav1.FormatLabelSelector(&labelSelector),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list pods: %v", err)
	}

	// 提取 pod 信息
	var podInfos []PodInfo
	for _, pod := range pods.Items {
		podInfo := PodInfo{
			Name:      pod.Name,
			Namespace: pod.Namespace,
			CreatedAt: pod.CreationTimestamp.Time,
			Status:    string(pod.Status.Phase),
			IP:        pod.Status.PodIP,
			Node:      pod.Spec.NodeName,
		}
		podInfos = append(podInfos, podInfo)
	}

	// 按创建时间排序 (最新的在前)
	sort.Slice(podInfos, func(i, j int) bool {
		return podInfos[i].CreatedAt.After(podInfos[j].CreatedAt)
	})

	return podInfos, nil
}

// PrintDeploymentPods 打印deployment的pod信息
func PrintDeploymentPods(mc string, deployment, namespace string) error {
	podInfos, err := GetDeploymentPodsSortedByCreationTime(mc, deployment, namespace)
	if err != nil {
		return err
	}

	fmt.Printf("Deployment '%s' 在命名空间 '%s' 中的 Pods (按创建时间排序):\n", deployment, namespace)
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	// 表头
	fmt.Fprintln(w, "Pod Name\tStatus\tCreated At\tIP\tNode")
	fmt.Fprintln(w, "--------\t------\t----------\t--\t----")

	for _, pod := range podInfos {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
			pod.Name,
			pod.Status,
			pod.CreatedAt.Format("2006-01-02 15:04:05"),
			pod.IP,
			pod.Node)
	}
	w.Flush()

	return nil
}

// DeletePod 删除指定命名空间下的指定 Pod
func DeletePod(mc, namespace, podName string) error {
	clientset := GetClientSet(mc, namespace)
	if clientset == nil {
		return fmt.Errorf("failed to create kubernetes client")
	}

	// 默认优雅终止，使用集群默认的优雅终止时间
	if err := clientset.CoreV1().Pods(namespace).Delete(context.TODO(), podName, metav1.DeleteOptions{}); err != nil {
		return fmt.Errorf("failed to delete pod %s/%s: %v", namespace, podName, err)
	}
	return nil
}

// DeletePodForce 强制删除指定 Pod（将优雅终止时间设置为 0）
func DeletePodForce(mc, namespace, podName string) string {
	clientset := GetClientSet(mc, namespace)
	if clientset == nil {
		return "failed to create kubernetes client"
	}

	zero := int64(0)
	if err := clientset.CoreV1().Pods(namespace).Delete(context.TODO(), podName, metav1.DeleteOptions{GracePeriodSeconds: &zero}); err != nil {
		return fmt.Sprintf("failed to force delete pod %s/%s: %v", namespace, podName, err)
	}
	return fmt.Sprintf("成功删除pod %s/%s", namespace, podName)
}
