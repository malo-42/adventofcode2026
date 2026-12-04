package util

import (
	"bufio"
	"log"
	"os"
	"strings"
)

func ReadLines(input_file string) []string {
	file, err := os.Open(input_file)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var lines []string
	sc := bufio.NewScanner(file)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if err := sc.Err(); err != nil {
		log.Fatal(err)
	}
	return lines
}

func ReadText(input_file string) string {
	data, err := os.ReadFile(input_file)
	if err != nil {
		log.Fatal(err)
	}
	s := string(data)
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", "")
	return s
}
