package main

import (
	"bufio"
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

func parse(line string) ([]string, error) {
	var numbers []string
	for _, group := range strings.Split(line, ",") {
		fields := strings.Fields(group)
		if len(fields) == 0 {
			return nil, fmt.Errorf("Please enter a number in each position.")
		}
		numbers = append(numbers, fields...)
	}
	if len(numbers) != 6 {
		return nil, fmt.Errorf("Expected 6 numbers, got %d.", len(numbers))
	}
	for _, number := range numbers {
		for _, ch := range number {
			if _, ok := glyphs[ch]; !ok {
				return nil, fmt.Errorf("Invalid character %q. Use only digits and dots.", ch)
			}
		}
	}
	return numbers, nil
}

func save(path string, numbers []string) error {
	var data bytes.Buffer
	if err := png.Encode(&data, render(numbers)); err != nil {
		return err
	}
	return os.WriteFile(path, data.Bytes(), 0644)
}

func main() {
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	path := filepath.Join(filepath.Dir(exe), "chloescreen.png")
	input := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("Type 6 numbers separated by spaces or commas (top row left to right, then bottom row):")
		if !input.Scan() {
			break
		}
		numbers, err := parse(input.Text())
		if err != nil {
			fmt.Println(err)
			continue
		}
		if err := save(path, numbers); err != nil {
			fmt.Println("Could not save the image:", err)
			continue
		}
		fmt.Println("Saved", path)
		fmt.Println("Toolscreen picks up changes automatically.")
	}
	if err := input.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
