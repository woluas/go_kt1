package main

import "fmt"

func main() {
	nums := []int{1, 4, 7, 10, 13}
	ch := make(chan int) 

	for _, n := range nums {
		go func(x int) { 
			ch <- x * x  
		}(n)
	}

	for range nums { 
		fmt.Println(<-ch) 
	}
}