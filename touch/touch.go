package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	hFlag := flag.Bool("h", false, "помощь по использованию команды")
	flag.Parse()
	args := flag.Args()
	if *hFlag {
		fmt.Println("touch:")
		fmt.Println("	Создать файл")
		fmt.Println("Примеры:")
		fmt.Println("	touch 123")
		fmt.Println("	touch 123.txt")
		return
	}
	if len(args) == 0 {
		fmt.Println("укажите имя файла")
		return
	}
	for _, file := range args {
		now := time.Now()
		_, err := os.Stat(file)
		if os.IsNotExist(err) {
			f, err := os.Create(file)
			if err != nil {
				fmt.Printf("ошибка создания %s: %v\n", file, err)
				continue
			}
			f.Close()
		} else {
			err = os.Chtimes(file, now, now)
			if err != nil {
				fmt.Printf("ошибка обновления %s: %v\n", file, err)
				continue
			}
		}
	}
}
