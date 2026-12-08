package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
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

func min(freq map[int]int) int {
	minn := math.MaxInt
	minf := math.MaxInt
	for n, f := range freq {
		if f < minf {
			minn = n
			minf = f
		}
	}

	return minn
}

func main() {
	file, err := os.Open("./input")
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

	min1 := min(freq)
	delete(freq, min1)
	min2 := min(freq)
	delete(freq, min2)
	min3 := min(freq)

	fmt.Println(min1*min2*min3)
}

