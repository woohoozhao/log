package glog

import (
	"log"
	"os"
)

var loger *log.Logger

func New() *log.Logger {
	loger = log.New(os.Stdout, "glog ", log.Ldate|log.Ltime|log.Lmicroseconds|log.Llongfile)
	return loger
}

func OutN(n int) {
	for i := range n {

		loger.Println("current value is ", i)
	}
}
