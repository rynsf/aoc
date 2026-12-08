package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		log.Fatal(err)
	}
	return n
}

func max(freq map[int]int) int {
	maxn := 0
	maxf := 0
	for n, f := range freq {
		if f > maxf {
			maxn = n
			maxf = f
		}
	}

	return maxn
}

func main() {
	file, err := os.Open("./input1")
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close() 

	sc := bufio.NewScanner(file)

	freq := make(map[int]int)

	for sc.Scan() {
		line := sc.Text()
		numStr := strings.TrimSpace(line)
		freq[atoi(numStr)]++
	}
	if err := sc.Err(); err != nil {
		log.Fatal(err)
	}

	max1 := max(freq)
	delete(freq, max1)
	max2 := max(freq)
	delete(freq, max2)
	max3 := max(freq)

	fmt.Println(max1*max2*max3)
}
