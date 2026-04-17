
package main

import (
	"flag"
	"fmt"

)

func main() {
	// 初始化日志
	

	// 命令行参数
	namespace := flag.String("n", "default", "命名空间")
	flag.Parse()

	// 调用 k8sutil 参数
	pods, err := ListPods(*namespace)
	if err != nil {
		ErrorLog("获取 Pod 列表失败: %v", err)
		return 
	}

	InfoLog("成功获取 %s 命名空间下的 Pod 列表: %v", *namespace, pods)
	fmt.Println("Pod 列表: ", pods)

	GoTest()
}