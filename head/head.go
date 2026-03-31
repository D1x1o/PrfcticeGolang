package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	nFlag := flag.Int("n", 10, "отобразить 'n' строк")
	cFlag := flag.Int("c", 0, "отобразить 'c' байт")
	hFlag := flag.Bool("h", false, "помощь по использованию команды")
	flag.Parse()
	args := flag.Args()

	if *hFlag {
		fmt.Println("head:")
		fmt.Println("	Возвращает первые 10 строк содержимого передаваемого файла, также")
		fmt.Println("	стандартное значение можно менять применяя ключ -n, для байтового")
		fmt.Println("	вывода применяется ключ -c")
		fmt.Println("	Принимается также использование отрицательных значений ключей, в таком ")
		fmt.Println("	случае функционал ключей будет применяться с конца содержимого файла")
		fmt.Println("Примеры:")
		fmt.Println("	head 123.txt")
		fmt.Println("	head -n 1 123.txt")
		fmt.Println("	head -n -1 123.txt")
		fmt.Println("	head -c 10 123.txt")
		fmt.Println("	head -c -10 123.txt")
		return
	}
	if len(args) == 0 {
		fmt.Println("укажите имя файла")
		return
	}
	filePath := args[0]
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	defer file.Close()

	if cFlag != nil && *cFlag > 0 {
		readBytes(file, *cFlag)
		return
	}
	readLines(file, *nFlag)
}

func readLines(file *os.File, n int) {
	scanner := bufio.NewScanner(file)
	var lines []string

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	total := len(lines)
	if n >= 0 {
		if n > total {
			n = total
		}
		for i := 0; i < n; i++ {
			fmt.Println(lines[i])
		}
	} else {
		n = -n
		if n > total {
			n = total
		}
		for i := 0; i < total-n; i++ {
			fmt.Println(lines[i])
		}
	}
}

func readBytes(file *os.File, n int) {
	info, err := file.Stat()
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}

	size := info.Size()

	if n > 0 {
		if int64(n) > size {
			n = int(size)
		}
		buf := make([]byte, n)
		_, err := file.Read(buf)
		if err != nil && err != io.EOF {
			fmt.Println("Ошибка", err)
			return
		}
		fmt.Print(string(buf))
		fmt.Printf("\n")
	} else if n < 0 {
		n = -n
		if int64(n) > size {
			n = int(size)
		}
		buf := make([]byte, size-int64(n))
		_, err := file.Read(buf)
		if err != nil && err != io.EOF {
			fmt.Println("Ошибка:", err)
			return
		}
		fmt.Print(string(buf))
		fmt.Printf("\n")
	}
}
