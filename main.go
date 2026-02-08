package main

import (
	"golog/glog"
)

func main() {
	n := 10
	logo := glog.New()
	logo.Println("start")
	glog.OutN(n)
	logo.Println("end")
}
