package main

import "fmt"

func main() {
	var minggu, uang, total int

	total = 0

	fmt.Scan(&minggu)

	for i := 0; i < minggu; i++ {
		fmt.Scan(&uang)
		total = total + uang
	}
	fmt.Println(total)
}
