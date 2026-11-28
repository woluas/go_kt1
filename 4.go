package main

import (
	"fmt"
	"strings"
)

func main() {
	s := "хештег грррр понедельник"
	words := strings.Split(s, " ") 
	var res string

	for i := len(words) - 1; i >= 0; i-- {
		res += words[i] 
		if i > 0 {
			res += " " 
		}
	}

	fmt.Println(res)
}