package main

import (
	"golog/glog"
)

func main() {
	n := 10
	glogo := glog.New()
	glogo.Println("start")
	glog.OutN(n)
	glogo.Println("end")
}
