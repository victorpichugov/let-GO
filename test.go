package main

import "fmt"

func main() {
	fmt.Print(fibonacci(10))
}

func fibonacci(n int) int {
	f1, f2 := 1, 1
	for i := 2; i < n; i++ {
		f1, f2 = f2, f1+f2
	}
	return f2
}
