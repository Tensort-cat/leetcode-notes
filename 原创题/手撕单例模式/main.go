package main

import (
	"fmt"
	"sync"
)

type Singleton struct{}

var (
	instance *Singleton
	once     sync.Once
)

func GetInstance() *Singleton {
	once.Do(func() {
		instance = new(Singleton)
	})

	return instance
}

func main() {
	instance1 := GetInstance()
	instance2 := GetInstance()

	fmt.Println(instance1 == instance2)
}
