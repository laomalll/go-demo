package version

// 首字母大写的变量，可跨包调用
var Version string = "0.0.1"
var BuildTime string = "2021-09-01"

// 首字母大写的函数，可跨包调用
func GetVersion() string {
	return Version
}
