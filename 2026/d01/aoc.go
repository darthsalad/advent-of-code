package main

import (
	"os"
	"fmt"
	"log"
	"math"
	"strings"
	"strconv"
)

func readFileToArr(path string) ([]string, error) {
	f, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	lines := strings.Fields(string(f))
	return lines, nil
}

func top3Freq(m map[string]int) []string {
	res := make([]string, 0, 3)
	
	for i := 0; i < 3; i++ {
		max := -1
		key := ""

		for k, v := range m {
			if v > max {
				max = v;
				key = k
			}
		}

		res = append(res, key)
		delete(m, key)
	}

	return res
}

func low3Freq(m map[string]int) []string {
	res := make([]string, 0, 3)
	
	for i := 0; i < 3; i++ {
		min := math.MaxInt32
		key := ""

		for k, v := range m {
			if v < min {
				min = v;
				key = k
			}
		}

		res = append(res, key)
		delete(m, key)
	}

	return res
}

func multiplyArr(arr []string) (int, error) {
	res := 1

	for _, i := range arr {
		n, err := strconv.Atoi(i)
		if err != nil  {
			return 0, err
		}

		res = res * n
	}

	return res, nil
}

func main() {
	ids, err := readFileToArr("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	freqMap := make(map[string]int)

	for _, s := range(ids) {
		if freqMap[s] == 0 {
			freqMap[s] = 1
		} else {
			freqMap[s]++
		}
	}

	// res := top3Freq(freqMap)
	res := low3Freq(freqMap)
	
	fmt.Println("raw nums:", res)

	mulRes, _ := multiplyArr(res)
	fmt.Println("multiply res:", mulRes)
}