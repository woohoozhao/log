package logger

type Logger interface {
	OutN(int)
}

var L Logger

func New(l Logger) {
	L = l
}
