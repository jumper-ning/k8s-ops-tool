package main

import (
	"errors"
	"os/exec"
	"strings"
	
)

// 列出指定命名空间的 Pod 名称
func ListPods(namespace string) ([]string, error) {
	cmd := exec.Command("kubectl", "get", "pods", "-n", "namespace", "-o", "name")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, errors.New(string(output))
	}

	pods := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(pods) == 0 || pods[0] == "" {
		return nil, errors.New("未找到 pod")
	}

	// 去掉pod/ 前缀
	for i, p := range pods {
		pods[i] = strings.TrimPrefix(p, "pod/")
	}

	return pods, nil
}