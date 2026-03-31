package main

import (
	"flag"
	"fmt"
	"runtime"
)

func main() {
	hFlag := flag.Bool("h", false, "помощь по использованию команды")
	flag.Parse()
	if *hFlag {
		fmt.Println("arch:")
		fmt.Println("	Возвращает архитектуру системы")
		return
	}
	arch := runtime.GOARCH

	switch arch {
	case "amd64":
		fmt.Println("x86_64")
	case "arm64":
		fmt.Println("aarch64")
	case "386":
		fmt.Println("i386")
	case "arm":
		fmt.Println("arm")
	default:
		fmt.Println(arch)
	}
}
