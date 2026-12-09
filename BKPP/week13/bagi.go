package main

import "fmt"

func main() {

	var x, y, total float64

	fmt.Scan(&x, &y)

	if y == 0 {
		total = 0
	} else {
		total = x / y
	}
	fmt.Println(total)
}
