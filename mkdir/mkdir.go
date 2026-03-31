package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	pFlag := flag.Bool("p", false, "создать цепочку директорий")
	hFlag := flag.Bool("h", false, "помощь по использованию команды")
	flag.Parse()
	args := flag.Args()
	if *hFlag {
		fmt.Println("mkdir:")
		fmt.Println("	Создаёт директорию или цепочку директорий с ключом -p")
		fmt.Println("Примеры:")
		fmt.Println("	mkdir 123")
		fmt.Println("	mkdir -p 123/123/123/123")
		return
	}
	if len(args) == 0 {
		fmt.Println("укажите имя директории")
		return
	}

	for _, path := range args {
		var err error
		if *pFlag {
			err = os.MkdirAll(path, 0755)
		} else {
			err = os.Mkdir(path, 0755)
		}

		if err != nil {
			fmt.Printf("Ошибка при создании %s: %v\n", path, err)
		}
	}
}
