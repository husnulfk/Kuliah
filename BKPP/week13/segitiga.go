package main

import "fmt"

func main() {
	count := 4

	for i := 0; i < count; i++ {
		for j := 0; j <= i; j++ {
			fmt.Print("*")
		}
		fmt.Println()
	}
}
