package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"sort"
)

func main() {
	file, err := os.Open("data2.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	repeated := make(map[int]int)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line_to_int, err := strconv.Atoi(line)
		if err != nil {
			fmt.Printf("no se pudo convertir %T %v a int: \n", line, err)
		}
		elem, ok := repeated[line_to_int]
		if ok {
			elem++
		} else {
			elem = 1
		}
		repeated[line_to_int] = elem
	}

	sorted := sortMapByValue(repeated)

	result := 1
	for _, pair := range sorted[:3] {
		result *= pair.key 
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println(result)
}

func sortMapByValue(m map[int]int) []struct {
	key  int
	val  int
} {
	pairs := make([]struct {
		key  int
		val  int
	}, len(m))

	i := 0
	for k, v := range m {
		pairs[i] = struct {
			key  int
			val  int
		}{k, v}
		i++
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].val < pairs[j].val // Ascendente por valor
	})

	return pairs
}
