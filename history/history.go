package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"
)

const defaultLimit = 20

func getHistoryFile() (string, error) {
	u, err := user.Current()
	if err != nil {
		return "", fmt.Errorf("не удалось определить текущего пользователя: %w", err)
	}

	shellPath := os.Getenv("SHELL")
	if shellPath == "" {
		return "", fmt.Errorf("переменная окружения SHELL не установлена")
	}

	shell := filepath.Base(shellPath)

	switch shell {
	case "bash":
		return filepath.Join(u.HomeDir, ".bash_history"), nil
	case "zsh":
		return filepath.Join(u.HomeDir, ".zsh_history"), nil
	case "fish":
		return filepath.Join(u.HomeDir, ".local", "share", "fish", "fish_history"), nil
	default:
		return "", fmt.Errorf("история для оболочки %s не поддерживается", shell)
	}
}

func printHistory(limit int) error {
	path, err := getHistoryFile()
	if err != nil {
		return err
	}

	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Файл истории не найден: %s\n", path)
			return nil
		}
		return fmt.Errorf("ошибка при открытии файла истории: %w", err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			lines = append(lines, line)
		}
	}

	start := len(lines) - limit
	if start < 0 {
		start = 0
	}

	for i, cmd := range lines[start:] {
		fmt.Printf("%5d  %s\n", i+1+start, cmd)
	}

	return nil
}

func main() {
	hFlag := flag.Bool("h", false, "помощь по использованию команды")
	flag.Parse()
	if *hFlag {
		fmt.Println("history:")
		fmt.Println("	Возвращает последние 20 команд в терминале")
		return
	}
	if err := printHistory(defaultLimit); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
		os.Exit(1)
	}
}
