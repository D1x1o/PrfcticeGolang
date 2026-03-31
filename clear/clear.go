package main

import (
	"flag"
	"fmt"
)

func main() {
	hFlag := flag.Bool("h", false, "помощь по использованию команды")
	flag.Parse()
	if *hFlag {
		fmt.Println("clear:")
		fmt.Println("	Очищает рабочую область")
		return
	}
	fmt.Printf("\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n")
}
