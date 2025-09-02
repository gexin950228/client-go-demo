package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	kubernetes_utils "client-go-demo/kubernetes-utils"
	"gopkg.in/ini.v1"
)

func ReadFile(path string) string {
	var content string
	file, err := os.Open(path)
	if err != nil {
		fmt.Println("打开配置文件失败")
		return ""
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		content += line
		fmt.Println(line)
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("读取文件时出错:", err)
		return ""
	}
	return content
}

func main() {
	mainConfigPath := flag.String("mc", "", "主配置文件路径")
	flag.Parse()
	var mainPathCommand string
	if *mainConfigPath == "" {
		mainPathCommand = "./config/config.ini"
	} else {
		mainPathCommand = *mainConfigPath
	}
	absPath, err := filepath.Abs(mainPathCommand)
	// content := ReadFile(absPath)
	// fmt.Printf("content of %v: %v\n", absPath, content)
	// if err != nil {
	// 	return
	// }
	// _, err = os.Stat(absPath)
	// if err != nil {
	// 	fmt.Println("文件不存在啊")
	// 	return
	// }
	cfg, err := ini.Load(absPath)
	if err != nil {
		fmt.Println(err)
	}

	k8sSection, err := cfg.GetSection("k8s")
	if err != nil {
		fmt.Println("没有找到k8s配置")
		fmt.Println(err.Error())
	}
	if k8sSection == nil {
		fmt.Println("没有找到k8s配置")
		return
	}
	pwd, _ := os.Getwd()
	kubeconfig := k8sSection.Key("configFile").String()
	kubeconfig, _ = filepath.Abs(filepath.Join(pwd, kubeconfig))

	// deploymentNames := kubernetes_utils.ListDeployments(kubeconfig, "kube-system")
	// fmt.Println("Deployments in namespace 'kube-system':")
	// for _, name := range deploymentNames {
	// 	fmt.Println(name)
	// }
	podList, err := kubernetes_utils.GetPodList(kubeconfig, "nginx-deployment", "default")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("PodList in namespace 'default':")
	for _, name := range podList {
		fmt.Println(name)
	}
}
