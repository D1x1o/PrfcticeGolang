package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
)

func main() {
	hFlag := flag.Bool("h", false, "помощь по использованию команды")
	flag.Parse()
	if *hFlag {
		fmt.Println("umane:")
		fmt.Println("	Возвращает различные сведения о компьютере")
		fmt.Println("Примеры:")
		fmt.Println("	uname -s")
		fmt.Println("	uname -n")
		fmt.Println("	uname -r")
		fmt.Println("	uname -v")
		fmt.Println("	uname -m")
		fmt.Println("	uname -a")
		return
	}
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-s", "--kernel-name":
			fmt.Println(runtime.GOOS)
			return
		case "-n", "--nodename":
			name, err := os.Hostname()
			if err != nil {
				fmt.Fprintln(os.Stderr, "Ошибка получения имени узла")
				os.Exit(1)
			}
			fmt.Println(name)
			return
		case "-r", "--kernel-release":
			fmt.Println(runtime.Version())
			return
		case "-v", "--kernel-version":
			fmt.Println("Go runtime")
			return
		case "-m", "--machine":
			fmt.Println(runtime.GOARCH)
			return
		case "-a", "--all":
			name, _ := os.Hostname()
			fmt.Printf("Linux %s %s %s %s\n", name, runtime.Version(), runtime.GOOS, runtime.GOARCH)
			return
		default:
			fmt.Fprintf(os.Stderr, "Использование: %s [-asnrvmp]\n", os.Args[0])
			os.Exit(2)
		}
	}

	fmt.Println(runtime.GOOS)
}
