package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		dstPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			return os.MkdirAll(dstPath, info.Mode())
		}

		if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
			return err
		}

		if err := copyFile(path, dstPath); err != nil {
			return err
		}

		if err := os.Chmod(dstPath, info.Mode()); err != nil {
			return err
		}

		if mtime, ok := info.Sys().(*syscall.Stat_t); ok {
			mtimeTime := time.Unix(int64(mtime.Mtim.Sec), int64(mtime.Mtim.Nsec))
			os.Chtimes(dstPath, mtimeTime, mtimeTime)
		}

		return nil
	})
}

func main() {
	hFlag := flag.Bool("h", false, "помощь по использованию команды")
	flag.Parse()
	if *hFlag {
		fmt.Println("cp:")
		fmt.Println("	Копирует файл или директорию из источника в путь назначения")
		fmt.Println("Пример:")
		fmt.Println("	cp home/user/1/text.txt home/user/1/Docs/")
		return
	}
	if len(os.Args) < 3 {
		fmt.Println("использование: cp {источник} {назначение}")
		os.Exit(1)
	}
	src := os.Args[1]
	dst := os.Args[2]

	srcInfo, err := os.Stat(src)
	if err != nil {
		log.Fatalf("Ошибка доступа к источнику: %v", err)
	}

	if srcInfo.IsDir() {
		if _, err := os.Stat(dst); !os.IsNotExist(err) {
			dst = filepath.Join(dst, srcInfo.Name())
		}
		if err := copyDir(src, dst); err != nil {
			log.Fatalf("Ошибка копирования каталога: %v", err)
		}
	} else {
		if dstInfo, _ := os.Stat(dst); dstInfo != nil && dstInfo.IsDir() {
			dst = filepath.Join(dst, srcInfo.Name())
		}
		if err := copyFile(src, dst); err != nil {
			log.Fatalf("Ошибка копирования файла: %v", err)
		}
	}
}
