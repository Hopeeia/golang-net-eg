package main

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"time"
)

func main() {
	url := "http://192.168.1.1"

	// 配置 HTTP 客户端：增加超时和忽略证书校验（防止 https 报错）
	client := &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	fmt.Printf("正在请求: %s ...\n", url)

	resp, err := client.Get(url)
	if err != nil {
		fmt.Printf("错误: 无法连接到路由器 (%v)\n", err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("状态码: %d\n", resp.StatusCode)

	// 读取前 512 字节的内容
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512))
	if err != nil {
		fmt.Printf("读取响应失败: %v\n", err)
		return
	}

	fmt.Println("--- 响应预览 ---")
	fmt.Println(string(body))
}
