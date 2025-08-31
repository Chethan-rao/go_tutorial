package main

import (
	"go_tutorials/cmd/tutorial_5/internal/api"
	"go_tutorials/cmd/tutorial_5/internal/logger"

	"github.com/pkg/errors"
)

func main() {
	logger.Init() // call directly

	logger.Info("Starting the program") // use global variable directly

	_, err := helper1()
	if err != nil {
		logger.Errorf("error occurred:\n%+v", err)
	}

	api.Get()
}

func helper1() (int, error) {
	if _, err := helper2(); err != nil {
		return 0, err
	}
	return 0, nil
}

func helper2() (int, error) {
	return 0, errors.New("helper2 error")
}
