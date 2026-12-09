package main

import "fmt"

func main() {
	var harga, total int

	total = 0

	fmt.Scan(&harga)

	if harga < 75000 {
		total = harga + 10000
		fmt.Println(total)
	}
}
