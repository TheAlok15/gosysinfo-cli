package internals

import (
	"fmt"
	"runtime"
)

func GetInfo(key string) {

	fmt.Println("=========System info=======")
	fmt.Printf("App name %s\n", key)
	fmt.Printf("Architecture %s\n", runtime.GOARCH)
	fmt.Printf("OS IS: %s\n", runtime.GOOS)
	fmt.Printf("Go Version: %s\n", runtime.Version())
	fmt.Printf("Number of CPUs: %d\n", runtime.NumCPU())



}