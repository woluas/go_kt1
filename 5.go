package main

import (
	"fmt"
	"strings"
)

func main() {
	s := strings.ToLower("abCdefAaf")
	runes := []rune(s)
	unique := true

	for i := 0; i < len(runes); i++ {
		for j := i + 1; j < len(runes); j++ {
			if runes[i] == runes[j] {
				unique = false
			}
		}
	}

	fmt.Println(unique)
}
