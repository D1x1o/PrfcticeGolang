package main

import (
	"archive/zip"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

var recursive = flag.Bool("r", false, "Рекурсивно добавлять каталоги")

func main() {
	flag.Parse()
	args := flag.Args()

	if len(args) < 2 {
		log.Fatal("Использование: zip [-r] архив.zip файл1 [файл2 ...]")
	}

	zipFilename := args[0]
	srcPaths := args[1:]

	zipFile, err := os.Create(zipFilename)
	if err != nil {
		log.Fatalf("Ошибка создания архива: %v", err)
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	for _, path := range srcPaths {
		err := addToZip(zipWriter, path, "")
		if err != nil {
			log.Printf("Ошибка: %v", err)
		}
	}
}

func addToZip(zipWriter *zip.Writer, srcPath, baseInZip string) error {
	info, err := os.Stat(srcPath)
	if err != nil {
		return fmt.Errorf("не найден файл: %s", srcPath)
	}

	// Если папка
	if info.IsDir() {
		if !*recursive {
			return fmt.Errorf("'%s' — каталог (используй -r)", srcPath)
		}

		// Добавляем саму папку в архив
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(filepath.Join(baseInZip, info.Name())) + "/"

		_, err = zipWriter.CreateHeader(header)
		if err != nil {
			return err
		}

		files, err := os.ReadDir(srcPath)
		if err != nil {
			return err
		}

		for _, f := range files {
			newPath := filepath.Join(srcPath, f.Name())
			newBase := filepath.Join(baseInZip, info.Name())

			err := addToZip(zipWriter, newPath, newBase)
			if err != nil {
				return err
			}
		}
		return nil
	}

	// Если файл
	file, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer file.Close()

	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}

	header.Name = filepath.ToSlash(filepath.Join(baseInZip, info.Name()))
	header.Method = zip.Deflate

	writer, err := zipWriter.CreateHeader(header)
	if err != nil {
		return err
	}

	_, err = io.Copy(writer, file)
	return err
}