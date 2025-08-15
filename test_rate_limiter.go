package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// 限流测试脚本
func testRateLimit() {
	fmt.Println("开始测试限流功能...")
	
	// 测试配置：设置较低的限流阈值
	fmt.Println("当前限流配置:")
	fmt.Println("- 最大请求数: 5 次/分钟")
	fmt.Println("- 时间窗口: 60 秒")
	
	// 测试快速连续请求
	client := &http.Client{}
	url := "http://localhost:8080/api/books"
	
	for i := 1; i <= 7; i++ {
		req, _ := http.NewRequest("GET", url, nil)
		resp, err := client.Do(req)
		
		if err != nil {
			fmt.Printf("请求 %d 失败: %v\n", i, err)
			continue
		}
		
		fmt.Printf("请求 %d: 状态码 %d\n", i, resp.StatusCode)
		
		if resp.StatusCode == http.StatusTooManyRequests {
			fmt.Printf("✅ 限流功能正常触发！请求 %d 被限制\n", i)
			break
		}
		
		resp.Body.Close()
		
		if i < 7 {
			time.Sleep(100 * time.Millisecond) // 快速连续请求
		}
	}
	
	fmt.Println("限流测试完成")
}

// 测试用户注册和登录
func testUserRegistration() {
	fmt.Println("开始测试用户注册功能...")
	
	// 测试用户注册
	registerData := map[string]interface{}{
		"name":     "测试用户",
		"email":    "testuser@example.com",
		"password": "testpass123",
	}
	
	jsonData, _ := json.Marshal(registerData)
	
	resp, err := http.Post("http://localhost:8080/api/auth/register", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("注册请求失败: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	fmt.Printf("注册响应状态码: %d\n", resp.StatusCode)
	
	// 测试用户登录
	loginData := map[string]interface{}{
		"email":    "testuser@example.com",
		"password": "testpass123",
	}
	
	jsonData, _ = json.Marshal(loginData)
	
	resp, err = http.Post("http://localhost:8080/api/auth/login", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("登录请求失败: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	fmt.Printf("登录响应状态码: %d\n", resp.StatusCode)
}

func main() {
	fmt.Println("图书管理系统测试工具")
	fmt.Println("1. 限流测试")
	fmt.Println("2. 用户注册测试")
	
	// 这里可以添加实际测试逻辑
	fmt.Println("测试工具已创建，请在应用程序运行时执行测试")
}