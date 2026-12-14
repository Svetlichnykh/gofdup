package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func reqStr(hint string, scanner *bufio.Scanner) (string, error) {
	fmt.Println(hint)
	fmt.Print("> ")
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}

	return strings.TrimSpace(scanner.Text()), nil
}

func reqInt(hint string, scanner *bufio.Scanner) (int, error) {
	text, err := reqStr(hint, scanner)
	if err != nil {
		return 0, err
	} else if text == "" {
		return 0, nil
	}

	num, err := strconv.Atoi(text)

	if err != nil {
		return 0, fmt.Errorf("некорректное число: %w", err)
	}
	if num <= 0 || num > 100 {
		return 0, fmt.Errorf("число воркеров должно быть в диапазоне от 1 до 100, получено: %d", num)
	}

	return num, nil

}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	dir, err := reqStr("Введите директорию (По умолчанию текущая):", scanner)
	if err != nil {
		fmt.Println("Ошибка ввода директории:", err)
		return
	}
	if dir == "" {
		dir = "./"
	}

	workersCount, err := reqInt("Введите число воркеров (по умолчанию 5):", scanner)
	if err != nil {
		fmt.Println("Ошибка ввода числа воркеров (от 1 до 100):", err)
		return
	}
	if workersCount == 0 {
		workersCount = 5
	}

	fmt.Println("Директория:", dir)
	fmt.Println("Число воркеров:", workersCount)
}
