package main

import (
	"golog/logger"
)

func main() {
	n := 10
	logger.New(logger.NewG())
	logger.L.OutN(n)
}
