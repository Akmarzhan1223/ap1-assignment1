package main

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

var ErrEmpty = errors.New("no ratings")

func Mean(ratings []int) (float64, error) {
	if len(ratings) == 0 {
		return 0, ErrEmpty
	}
	sum := 0
	for _, r := range ratings {
		sum += r
	}
	return float64(sum) / float64(len(ratings)), nil
}

func Median(ratings []int) (float64, error) {
	if len(ratings) == 0 {
		return 0, ErrEmpty
	}
	copyRatings := make([]int, len(ratings))
	copy(copyRatings, ratings)
	sort.Ints(copyRatings)

	mid := len(copyRatings) / 2
	if len(copyRatings)%2 == 0 {
		return float64(copyRatings[mid-1]+copyRatings[mid]) / 2.0, nil
	}
	return float64(copyRatings[mid]), nil
}

func MinMax(ratings []int) (int, int, error) {
	if len(ratings) == 0 {
		return 0, 0, ErrEmpty
	}
	min, max := ratings[0], ratings[0]
	for _, r := range ratings {
		if r < min {
			min = r
		}
		if r > max {
			max = r
		}
	}
	return min, max, nil
}

func Histogram(ratings []int) map[int]int {
	hist := make(map[int]int)
	for _, r := range ratings {
		rounded := int(math.Round(float64(r)))
		if rounded >= 1 && rounded <= 5 {
			hist[rounded]++
		}
	}
	return hist
}

func Top1(ratings []int, n int) []int {
	if len(ratings) == 0 || n <= 0 {
		return []int{}
	}
	copyRatings := make([]int, len(ratings))
	copy(copyRatings, ratings)
	sort.Sort(sort.Reverse(sort.IntSlice(copyRatings)))

	if n > len(copyRatings) {
		n = len(copyRatings)
	}
	return copyRatings[:n]
}

func main() {
	ratings := []int{4, 5, 3, 5, 2, 5, 4, 1, 4, 5}
	var empty []int

	fmt.Println("Use the ratings 4, 5, 3, 5, 2, 5, 4, 1, 4, 5 and an empty slice")
	fmt.Println()

	hist := Histogram(ratings)
	for i := 1; i <= 5; i++ {
		fmt.Printf("rating %d: %d\n", i, hist[i])
	}
	fmt.Println()

	for i := 1; i <= 5; i++ {
		fmt.Printf("%d: ", i)
		for j := 0; j < hist[i]; j++ {
			fmt.Print("#")
		}
		fmt.Println()
	}
	fmt.Println()

	fmt.Println("top 3:", Top1(ratings, 3))
	fmt.Println("top 10:", Top1(ratings, 10))
	fmt.Println()

	_, err := Median(empty)
	fmt.Printf("Median(empty): %v\n", err)

	_, err = Mean(empty)
	fmt.Printf("Mean(empty): %v\n", err)
}
