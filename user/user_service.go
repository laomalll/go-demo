package main

import "fmt"

type UserService struct {
	users []*User // 用来存储用户信息的切片
}

func NewUserService() *UserService {
	return &UserService{
		users: make([]*User, 0),
	}
}

// 添加用户
func (us *UserService) AddUser(user *User) {
	if user != nil {
		us.users = append(us.users, user)
		fmt.Printf("用户 %s 添加成功\n", user.Name)
	}
}

// 通过ID查找用户
func (us *UserService) FindUserByID(id int) *User {
	for _, user := range us.users {
		if user.ID == id {
			return user
		}
	}
	return nil
}

// 打印所有用户信息
func (us *UserService) ListAllUsers() {
	fmt.Println("=== 所有用户 ===")
	for _, user := range us.users {
		user.DisplayInfo()
	}
}
