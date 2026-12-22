// Package basics practises types, loops, switch and multiple results.
package basics

import "strconv"

// Grade turns exam marks into a letter.
func Grade(marks int) string {
	switch {
	case marks < 0 || marks > 100:
		return "invalid"
	case marks >= 90:
		return "A"
	case marks >= 75:
		return "B"
	case marks >= 50:
		return "C"
	default:
		return "F"
	}
}

// FizzBuzz returns the words for 1..n.
func FizzBuzz(n int) []string {
	out := []string{}
	for i := 1; i <= n; i++ {
		switch {
		case i%15 == 0:
			out = append(out, "FizzBuzz")
		case i%3 == 0:
			out = append(out, "Fizz")
		case i%5 == 0:
			out = append(out, "Buzz")
		default:
			out = append(out, strconv.Itoa(i))
		}
	}
	return out
}

// SumDigits adds the decimal digits of n.
func SumDigits(n int) int {
	if n < 0 {
		n = -n
	}
	sum := 0
	for n > 0 {
		sum += n % 10
		n /= 10
	}
	return sum
}

// ByteAndRuneCount returns how many bytes and runes s has.
func ByteAndRuneCount(s string) (bytes, runes int) {
	bytes = len(s)
	for range s {
		runes++
	}
	return
}

// Reverse returns s backwards, rune by rune.
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}
