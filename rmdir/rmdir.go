package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	pFlag := flag.Bool("p", false, "создать родительскую директорию")
	hFlag := flag.Bool("h", false, "помощь по использованию команды")
	flag.Parse()
	args := flag.Args()
	if *hFlag {
		fmt.Println("rmdir:")
		fmt.Println("	Удалить директорию или цепочку директорий с ключом -p")
		fmt.Println("Примеры:")
		fmt.Println("	rmdir 123")
		fmt.Println("	rmdir -p 123/123/123/123")
		return
	}
	if len(args) == 0 {
		fmt.Println("укажите имя директории")
		return
	}

	for _, path := range args {
		var err error
		if *pFlag {
			err = removeParents(path)
		} else {
			err = os.Remove(path)
		}
		if err != nil {
			fmt.Printf("Ошибка при удалении %s: %v\n", path, err)
		}
	}
}

func removeParents(path string) error {
	for {
		err := os.Remove(path)
		if err != nil {
			return err
		}
		parent := getParent(path)
		if parent == path || parent == "" {
			break
		}
		path = parent
	}
	return nil
}
func getParent(path string) string {
	lastSlash := -1
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			lastSlash = i
			break
		}
	}
	if lastSlash == -1 {
		return ""
	}

	return path[:lastSlash]
}
