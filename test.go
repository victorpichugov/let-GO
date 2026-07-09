package main

import (
	"fmt"
)

// Создание среза - make([]T, length, capacity)

// Встроенные функции для работы со срезами
// func append(slice []Type, elems ...Type) []Type

// func copy(dst, src []Type) int

// func main() {
// 	var array = [10]int{2, 3, 4, 5, 6, 7, 8, 4, 5, 5} // создание массива
// 	slice := array[5:10]                              // создание среза из массива
// 	fmt.Println(slice)
// 	fmt.Println(cap(slice)) // емкость среза
// 	fmt.Printf("%p", slice)

// 	slice = append(slice, 2, 3, 5)
// 	fmt.Println(slice)
// 	fmt.Println(cap(slice)) // обновил емкость среза
// 	fmt.Printf("%p", slice)

// }

// func fnA(a [3]int) {
// 	a[1] = 15
// }

// func fnB(a []int) {
// 	a[1] = 15
// }

// func main() {
// 	a := [3]int{1, 2, 3}
// 	b := []int{1, 2, 3}

// 	fnA(a)
// 	fnB(b)

// 	fmt.Println(a) // [1 2 3]
// 	fmt.Println(b) // [1 15 3]
// }

// func main() {
// 	var n int

// 	fmt.Scan(&n)

// 	slice := make([]int, n)

// 	for i := 0; i < n; i++ {
// 		fmt.Scan(&slice[i])
// 	}

// 	fmt.Println(slice[3])
// }

func main() {
	var n, count int
	fmt.Scan(&n)
	slice := make([]int, n)

	for i := 0; i < n; i++ {
		fmt.Scan(&slice[i])
		if slice[i] > 0 {
			count += 1
		}
	}

	fmt.Print(count)
}
