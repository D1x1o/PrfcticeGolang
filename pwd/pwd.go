package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	hFlag := flag.Bool("h", false, "помощь по использованию команды")
	flag.Parse()
	if *hFlag {
		fmt.Println("pwd:")
		fmt.Println("	Возвращает текущую директорию")
		return
	}
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println(wd)
}
