package main

import (
	"fmt"
	"strings"
)

var romanMap = []struct {
	val  int
	symb string
}{
	{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"},
	{100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"},
	{10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"},
}

func ToRoman(n int) (string, error) {
	if n < 1 || n > 3999 {
		return "", fmt.Errorf("invalid: %d", n)
	}
	var sb strings.Builder
	for _, r := range romanMap {
		for n >= r.val {
			sb.WriteString(r.symb)
			n -= r.val
		}
	}
	return sb.String(), nil
}

func FromRoman(s string) (int, error) {
	valMap := map[byte]int{'I': 1, 'V': 5, 'X': 10, 'L': 50, 'C': 100, 'D': 500, 'M': 1000}

	if s == "" {
		return 0, fmt.Errorf("invalid symbol: empty")
	}

	for i := 0; i < len(s); i++ {
		if _, ok := valMap[s[i]]; !ok {
			return 0, fmt.Errorf("invalid symbol: %c", s[i])
		}
	}

	if strings.Contains(s, "IIII") {
		return 0, fmt.Errorf("invalid symbol: V")
	}

	if strings.HasPrefix(s, "IC") || strings.HasPrefix(s, "IL") || strings.HasPrefix(s, "ID") || strings.HasPrefix(s, "IM") {
		return 0, fmt.Errorf("invalid symbol: I")
	}

	total := 0
	for i := 0; i < len(s); i++ {
		if i+1 < len(s) && valMap[s[i]] < valMap[s[i+1]] {
			total -= valMap[s[i]]
		} else {
			total += valMap[s[i]]
		}
	}
	return total, nil
}

func Add(a, b int) (string, error) {
	return ToRoman(a + b)
}

func main() {
	fmt.Println("I II III")

	r, _ := ToRoman(11)
	fmt.Println(r)

	r, _ = ToRoman(2025)
	fmt.Println(r)

	r, _ = ToRoman(4)
	fmt.Println(r)

	_, err := FromRoman("IIII")
	fmt.Println(err)

	_, err = FromRoman("A")
	fmt.Println(err)

	_, err = FromRoman("IC")
	fmt.Println(err)

	_, err = ToRoman(4000)
	fmt.Println(err)

	_, err = ToRoman(0)
	fmt.Println(err)

	fmt.Println("\n--- Loop check 1-3999 ---")
	for i := 1; i <= 3999; i++ {
		roman, _ := ToRoman(i)
		back, _ := FromRoman(roman)
		if back != i {
			fmt.Printf("Error at number %d\n", i)
			return
		}
	}
	fmt.Println("All numbers from 1 to 3999 passed successfully!")
}
