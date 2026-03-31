package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

func main() {
	hFlag := flag.Bool("help", false, "помощь по использованию команды")
	showAll := flag.Bool("a", false, "показывать скрытые файлы")
	recursive := flag.Bool("R", false, "рекурсивный обход поддиректорий")
	longFormat := flag.Bool("l", false, "подробный формат вывода")
	reverse := flag.Bool("r", false, "обратный порядок сортировки")
	humanReadable := flag.Bool("h", false, "человеко-читаемые размеры файлов")

	if *hFlag {
		fmt.Println("ls:")
		fmt.Println("	Возвращает содержимое директории, принимает ключи ")
		fmt.Println("Примеры:")
		fmt.Println("	ls -a 		(отображение скрытых файлов)")
		fmt.Println("	ls -l 		(подробное отображение)")
		fmt.Println("	ls -R 		(рекурсивное отображение)")
		fmt.Println("	ls -r 		(отображение в обраном порядке)")
		fmt.Println("	ls -h 		(человеко-читаемые размеры)")
		fmt.Println("	ls -la 		(комбинированные ключи)")
		fmt.Println("	ls -l -a -h /home (с указанием пути)")

		return
	}
	flag.Parse()

	args := flag.Args()
	path := "."
	if len(args) > 0 {
		path = args[0]
	}

	err := listDirectory(path, *showAll, *recursive, *longFormat, *reverse, *humanReadable, 0)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ls: %v\n", err)
		os.Exit(1)
	}
}

func listDirectory(path string, showAll, recursive, longFormat, reverse, humanReadable bool, depth int) error {

	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	var filteredEntries []fs.DirEntry
	for _, entry := range entries {
		if !showAll && strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		filteredEntries = append(filteredEntries, entry)
	}

	sort.Slice(filteredEntries, func(i, j int) bool {
		if reverse {
			return filteredEntries[i].Name() > filteredEntries[j].Name()
		}
		return filteredEntries[i].Name() < filteredEntries[j].Name()
	})

	if recursive && depth > 0 {
		fmt.Printf("\n%s:\n", path)
	}

	if longFormat {
		printLongFormat(path, filteredEntries, humanReadable)
	} else {
		printShortFormat(filteredEntries)
	}

	if recursive {
		for _, entry := range filteredEntries {
			if entry.IsDir() {
				subPath := filepath.Join(path, entry.Name())
				listDirectory(subPath, showAll, recursive, longFormat, reverse, humanReadable, depth+1)
			}
		}
	}

	return nil
}

func printShortFormat(entries []fs.DirEntry) {
	if len(entries) == 0 {
		return
	}

	for i, entry := range entries {
		if i > 0 {
			fmt.Print("  ")
		}
		fmt.Print(entry.Name())
	}
	fmt.Println()
}

func printLongFormat(path string, entries []fs.DirEntry, humanReadable bool) {
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			fmt.Fprintf(os.Stderr, "ls: %v\n", err)
			continue
		}

		mode := info.Mode()
		fmt.Print(mode.String())

		fmt.Printf(" %2d", 1)

		if stat, ok := info.Sys().(*syscall.Stat_t); ok {
			fmt.Printf(" %-8d %-8d", stat.Uid, stat.Gid)
		} else {
			fmt.Print(" -        -       ")
		}

		size := info.Size()
		if humanReadable {
			fmt.Printf(" %6s", humanizeSize(size))
		} else {
			fmt.Printf(" %6d", size)
		}

		modTime := info.ModTime()
		fmt.Printf(" %s ", modTime.Format("Jan _2 15:04"))

		fmt.Print(entry.Name())
		if entry.IsDir() {
			fmt.Print("/")
		} else if mode&os.ModeSymlink != 0 {
			if link, err := os.Readlink(filepath.Join(path, entry.Name())); err == nil {
				fmt.Printf(" -> %s", link)
			}
		}
		fmt.Println()
	}
}

func humanizeSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%dB", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	switch exp {
	case 0:
		return fmt.Sprintf("%.1fK", float64(size)/float64(div))
	case 1:
		return fmt.Sprintf("%.1fM", float64(size)/float64(div))
	case 2:
		return fmt.Sprintf("%.1fG", float64(size)/float64(div))
	default:
		return fmt.Sprintf("%.1fT", float64(size)/float64(div))
	}
}
