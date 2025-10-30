package main

import (
	"errors"
	"fmt"
)

type test interface{}

func main() {
	loadApp()
}

func readFile() error {
	return errors.New("file not found")
}

func parseConfig() error {
	err := readFile()
	if err != nil {
		return fmt.Errorf("parse config file error: %w", err)
	}
	return nil
}

func loadApp() error {
	err := parseConfig()
	if err != nil {
		return fmt.Errorf("load app failed: %w", err)
	}
	return nil
}

//func first(i int) (int, error) {
//	if i < 0 {
//		return 0, fmt.Errorf("%d is out of range", i)
//	} else {
//		return second(i), nil
//	}
//}
//
//func second(i int) (int, error) {
//	if i < 0 {
//		return 0, fmt.Errorf("%d is out of range", i)
//	} else {
//		return second(i), nil
//	}
//}
