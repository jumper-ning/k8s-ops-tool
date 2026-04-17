// 理解 go mod init/get/tidy 命令
// 练习：初始化项目、管理依赖、规范项目结构

// # 1. 创建项目目录
// mkdir k8s-ops-tool
// cd k8s-ops-tool

// # 2. 初始化 module
// go mod init github.com/你的用户名/k8s-ops-tool

// # 3. 创建 main.go
// touch main.go

// # 4. 安装依赖（如 yaml、resty 等）
// go get gopkg.in/yaml.v3
// go get github.com/go-resty/resty/v2

// # 5. 整理依赖（删除未使用的）
// go mod tidy

package main

import (
	"fmt"
	"flag"

	"github.com/go-resty/resty/v2"
	"gopkg.in/yaml.v3"
)

func GoTest() {
	// 验证依赖导入
	fmt.Println("=== Go Module 测试 ===")

	// yaml测试
	data := map[string]string{"name": "k8s-ops-tool", "version": "1.0.0"}
	yamlData, _ := yaml.Marshal(data)
	fmt.Println("YAML 生成", string(yamlData))

	// resty 测试（HTTP 客户端，运维调用 API 常用）
	client := resty.New()

	weburl := flag.String("url", "","-url 输入访问的网站地址")
	// 解析参数
	flag.Parse()
	if *weburl == "" {
		fmt.Println("请输入访问的网站地址")
		flag.Usage()
		return
	}
	
	resp, err := client.R().Get(*weburl)
	if err != nil {
		fmt.Println("HTTP 请求失败: ", err)
		return
	}
	// fmt.Println("HTTP 响应: ", resp.Status())
	fmt.Println("HTTP 响应: ", resp.Result())
}