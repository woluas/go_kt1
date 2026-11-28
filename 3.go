package main

import "fmt"

func main() {
	s := "хештеггррррпонедельник"
	runes := []rune(s) 
	var res string     

	for i := len(runes) - 1; i >= 0; i-- {
		res += string(runes[i]) 
	}

	fmt.Println(res)
}