package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	hFlag := flag.Bool("h", false, "помощь по использованию команды")
	flag.Parse()
	if *hFlag {
		fmt.Println("file:")
		fmt.Println("	Возвращает тип объекта")
		fmt.Println("Примеры:")
		fmt.Println("	file 123")
		fmt.Println("	file 123/123.txt")
		return
	}
	if len(os.Args) < 2 {
		fmt.Println("укажите файл")
		return
	}
	for _, path := range os.Args[1:] {
		info, err := os.Stat(path)
		if err != nil {
			fmt.Printf("%s: Ошибка: %v\n", path, err)
			continue
		}
		if info.IsDir() {
			fmt.Printf("%s: каталог\n", path)
			continue
		}
		fileType := detectFileType(path)
		fmt.Printf("%s: %s\n", path, fileType)
	}
}

func detectFileType(path string) string {
	ext := filepath.Ext(path)
	switch ext {
	case ".txt":
		return "текстовый файл"
	case ".go":
		return "Go исходный код"
	case ".cpp", ".h", ".c":
		return "C/С++ исходный код"
	case ".jpg", ".jpeg":
		return "JPEG изображение"
	case ".png":
		return "PNG изображение"
	case ".zip":
		return "ZIP сжатый архив"
	case ".gif":
		return "GIF изображение"
	case ".pdf":
		return "PDF документ"
	case ".tar", ".gz":
		return "архив tar/gzip"
	default:
		return detectBinaryOrText(path)
	}
}

func detectBinaryOrText(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return "невозможно открыть файл"
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil && err != io.EOF {
		return "ошибка чтения"
	}

	for i := 0; i < n; i++ {
		if buf[i] == 0 {
			return "бинарный файл"
		}
	}

	return "текстовый файл"
}
