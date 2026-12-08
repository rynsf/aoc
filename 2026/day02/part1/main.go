package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func char2index(c rune) int {
	switch c {
	case 'r':
		return 5
	case 'o':
		return 4
	case 'y':
		return 3
	case 'g':
		return 2
	case 'b':
		return 1
	case 'v':
		return 0
	}
	return 0
}

func main() {
	file, err := os.Open("./input")
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close() 

	sc := bufio.NewScanner(file)

	sc.Scan()
	line := strings.TrimSpace(sc.Text())
	if err := sc.Err(); err != nil {
		log.Fatal(err)
	}

	steps := 0
	current := 'r'

	for _, c := range line {
		from := char2index(current) 
		to := char2index(c)
		s := ((from + 5 - to) % 6) + 1
		fmt.Println(s)
		steps += s
		current = c
	}

	fmt.Println(steps)
}

