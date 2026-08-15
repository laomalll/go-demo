package main

import (
	"fmt"
	"go-demo/myapp/mongodb"
	"go-demo/myapp/nsq"
	"go-demo/myapp/redis"
)

func main() {
	fmt.Println("============main start==============")
	mongodb.Hello()
	nsq.Hello()
	redis.Hello()
}
