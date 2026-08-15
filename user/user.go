package main

import (
	"fmt"
	"go-demo/common"
	"time"
)

func init() {
	fmt.Println("user包初始化完成")
}

func SayHello() {
	fmt.Println("mongodbConfig.go say hello")
}

// User结构体
type User struct {
	ID       int
	Name     string
	Email    string
	password string // 未导出字段，包外不可访问
}

// 打印用户信息
func (u *User) DisplayInfo() {
	fmt.Printf("用户ID: %d, 姓名: %s, 邮箱: %s\n", u.ID, u.Name, u.Email)
}

// 验证密码长度，包名是小写开头，包外不可访问
func (u *User) validatePassword() bool {
	return len(u.password) >= 6
}

// 创建用户
func CreateUser(name, email, password string) *User {
	// 打印日志
	common.LogOperation("创建用户")

	// 创建用户
	user := &User{
		ID:       generateID(),
		Name:     name,
		Email:    email,
		password: password,
	}

	// 验证密码长度
	if !user.validatePassword() {
		fmt.Println("密码强度不足")
		return nil
	}

	return user
}

// 根据时间戳生成用户ID
func generateID() int {
	return int(time.Now().Unix())
}
