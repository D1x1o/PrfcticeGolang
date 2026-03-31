package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
)

func processFile(reader io.Reader, writer io.Writer, filename string, numberNonBlank bool) {
	scanner := bufio.NewScanner(reader)
	lineNumber := 1

	for scanner.Scan() {
		line := scanner.Text()

		if numberNonBlank {
			if line != "" {
				fmt.Fprintf(writer, "%6d  %s\n", lineNumber, line)
				lineNumber++
			} else {
				fmt.Fprintln(writer, line)
			}
		} else {
			fmt.Fprintf(writer, "%6d  %s\n", lineNumber, line)
			lineNumber++
		}
	}
}

func main() {
	hFlag := flag.Bool("h", false, "помощь по использованию команды")
	bFlag := flag.Bool("b", false, "Нумеровать только непустые строки ")
	flag.Parse()
	if *hFlag {
		fmt.Println("nl:")
		fmt.Println("	Возвращает передаваемый файл нумеруя его строки")
		fmt.Println("	доступно нумерование только заполненых строк ключом -b")
		fmt.Println("Примеры:")
		fmt.Println("	nl 123.txt")
		fmt.Println("	nl -b 123.txt")
		return
	}
	if flag.NArg() == 0 {
		processFile(os.Stdin, os.Stdout, "", *bFlag)
		return
	}
	for _, filename := range flag.Args() {
		file, err := os.Open(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "nl: %s: %v\n", filename, err)
			continue
		}

		fmt.Fprintf(os.Stdout, "==> %s <==\n", filename)
		processFile(file, os.Stdout, filename, *bFlag)

		file.Close()
		if flag.NArg() > 1 {
			fmt.Fprintln(os.Stdout)
		}
	}
}
