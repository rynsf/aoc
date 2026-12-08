package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("./input")
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close() 

	sc := bufio.NewScanner(file)
	freq := make(map[rune]int)

	sc.Scan()
	line := strings.TrimSpace(sc.Text())
	if err := sc.Err(); err != nil {
		log.Fatal(err)
	}

	for _, c := range line {
		freq[c]++
	}

	fmt.Println(freq)

	steps := 0
	lenght := len(line)
	for _, c := range "rvbgyo" {
		for freq[c] > 0 {
			steps += 6
			freq[c]--
			lenght--
			fmt.Printf("%c, %d\n", c, steps)
		}
		if lenght > 0 {
			steps--
		}
	}

	fmt.Println(steps)
}
