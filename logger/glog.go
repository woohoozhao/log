package logger

import (
	"log"
	"os"
)

type Glogger struct {
	logger *log.Logger
}

func NewG() *Glogger {
	logger := log.New(os.Stdout, "glog ", log.Ldate|log.Ltime|log.Lmicroseconds|log.Llongfile)
	return &Glogger{
		logger: logger,
	}
}

func (l *Glogger) OutN(n int) {
	for i := range n {
		l.logger.Println("current value is ", i)
	}
}
