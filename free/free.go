package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type MemInfo struct {
	MemTotal  uint64
	MemFree   uint64
	Buffers   uint64
	Cached    uint64
	SwapTotal uint64
	SwapFree  uint64
}

func parseMemInfo() (*MemInfo, error) {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	mem := &MemInfo{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) < 3 {
			continue
		}

		key := parts[0][:len(parts[0])-1]
		value, err := strconv.ParseUint(parts[1], 10, 64)
		if err != nil {
			continue
		}

		switch key {
		case "MemTotal":
			mem.MemTotal = value
		case "MemFree":
			mem.MemFree = value
		case "Buffers":
			mem.Buffers = value
		case "Cached":
			mem.Cached = value
		case "SwapTotal":
			mem.SwapTotal = value
		case "SwapFree":
			mem.SwapFree = value
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return mem, nil
}

func kbToMiB(kb uint64) float64 {
	return float64(kb) / 1024.0
}

func main() {
	hFlag := flag.Bool("h", false, "помощь по использованию команды")
	flag.Parse()
	if *hFlag {
		fmt.Println("free:")
		fmt.Println("	Возвращает таблицу использования ОЗУ")
		return
	}
	mem, err := parseMemInfo()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
		os.Exit(1)
	}

	usedKB := mem.MemTotal - mem.MemFree - mem.Buffers - mem.Cached

	fmt.Println("       всего        использовано       свободно      общая   буферы/кэш   доступно")
	fmt.Printf("Память: %8.0f MiB %8.0f MiB %8.0f MiB %8.0f MiB %8.0f MiB %8.0f MiB\n",
		kbToMiB(mem.MemTotal),
		kbToMiB(usedKB),
		kbToMiB(mem.MemFree),
		kbToMiB(mem.Buffers+mem.Cached),
		kbToMiB(mem.Buffers),
		kbToMiB(mem.MemTotal-usedKB),
	)

	swapUsedKB := mem.SwapTotal - mem.SwapFree

	fmt.Printf("Swap:   %8.0f MiB %8.0f MiB %8.0f MiB\n",
		kbToMiB(mem.SwapTotal),
		kbToMiB(swapUsedKB),
		kbToMiB(mem.SwapFree),
	)
}
