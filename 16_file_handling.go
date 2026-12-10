//go:build ignore

// File handling. Check every error and defer Close.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func run() error {
	file, err := os.CreateTemp("", "sales-*.csv")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	if _, err := file.WriteString("pen,3\nbook,1\nbag,2\n"); err != nil {
		return err
	}
	if _, err := file.Seek(0, 0); err != nil {
		return err
	}
	total := 0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		_, qty, _ := strings.Cut(scanner.Text(), ",")
		n, err := strconv.Atoi(qty)
		if err != nil {
			return err
		}
		total += n
	}
	fmt.Println("items sold:", total)
	return scanner.Err()
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
