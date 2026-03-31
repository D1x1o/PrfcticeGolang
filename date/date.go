package main

import (
	"flag"
	"fmt"
	"time"
)

func main() {
	hFlag := flag.Bool("h", false, "помощь по использованию команды")
	flag.Parse()
	if *hFlag {
		fmt.Println("date:")
		fmt.Println("	Отображает текущую дату")
		return
	}
	now := time.Now()
	fmt.Println(now.Format(time.RFC1123))
}
