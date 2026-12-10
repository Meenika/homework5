package common

import (
	"bufio"
	"errors"
	"os"
	"strings"
)

// TODO: ReadFileOrDefault должен прочитать файл. Если файла нет — вернуть defaultValue без ошибки. Другие ошибки вернуть наружу.
func ReadFileOrDefault(path string, defaultValue string) (string, error) { 
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return defaultValue, nil
		}
		return "", err
	}
	return string(data), nil
}

// TODO: WriteFileLines должен записать строки в файл, каждую с переводом строки в конце.
func WriteFileLines(path string, lines []string) error { 
	var builder strings.Builder
	for _, line := range lines {
		builder.WriteString(line)
		builder.WriteString("\n")
	}
	return os.WriteFile(path, []byte(builder.String()), 0o644)
}

// TODO: CountFileLines должен открыть файл, посчитать строки через Scanner и вернуть ошибку открытия или сканирования.
func CountFileLines(path string) (int, error) { 
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	count := 0
	for scanner.Scan() {
		count++
	}
	if err := scanner.Err(); err != nil {
		return 0, err
	}
	return count, nil
}

func Example() string {
	var out strings.Builder
	out.WriteString("common file tasks")
	return out.String()
}
