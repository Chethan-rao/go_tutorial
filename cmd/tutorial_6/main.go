package main

import (
	"fmt"
	"go_tutorials/cmd/tutorial_6/internal/api"
	"go_tutorials/cmd/tutorial_6/internal/logger"

	"errors"
	"runtime"
)

func main() {
	// Initialize the logger singleton
	logger.Init()

	defer func() {
		logger.Sync()
	}()

	logger.Info("Starting the program")

	err := helper1()
	if err != nil {
		logger.Errorf("error occurred: %+v", err)
	}

	api.Get()
}

func helper1() error {
	err := helper2()
	if err != nil {
		return wrapError("helper1 failed", err)
	}
	return nil
}

func helper2() error {
	return wrapError("helper2 error", errors.New("something went wrong"))
}

func wrapError(msg string, err error) error {
	pc, file, line, _ := runtime.Caller(1)
	fn := runtime.FuncForPC(pc).Name()
	return fmt.Errorf("%s\n\tat %s (%s:%d): %w", msg, fn, file, line, err)
}
