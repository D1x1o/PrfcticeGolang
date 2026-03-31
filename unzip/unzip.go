package main

import (
	"archive/zip"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
)

var destDir = flag.String("d", ".", "Каталог для распаковки")

func main() {
	flag.Parse()
	args := flag.Args()

	if len(args) < 1 {
		log.Fatal("Использование: unzip [-d папка] архив.zip")
	}

	zipFile := args[0]

	err := unzip(zipFile, *destDir)
	if err != nil {
		log.Fatalf("Ошибка: %v", err)
	}
}

func unzip(src, dest string) error {
	reader, err := zip.OpenReader(src)
	if err != nil {
		return fmt.Errorf("не удалось открыть архив: %v", err)
	}
	defer reader.Close()

	for _, file := range reader.File {
		err := extractFile(file, dest)
		if err != nil {
			return err
		}
	}

	return nil
}

func extractFile(f *zip.File, dest string) error {
	path := filepath.Join(dest, f.Name)

	absDest, err := filepath.Abs(dest)
	if err != nil {
		return err
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	if !strings.HasPrefix(absPath, absDest+string(os.PathSeparator)) && absPath != absDest {
		return fmt.Errorf("небезопасный путь: %s", absPath)
	}

	if f.FileInfo().IsDir() {
		return os.MkdirAll(absPath, os.ModePerm)
	}

	if err := os.MkdirAll(filepath.Dir(absPath), os.ModePerm); err != nil {
		return err
	}

	srcFile, err := f.Open()
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(absPath)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}
