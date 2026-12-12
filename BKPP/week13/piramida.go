<<<<<<< HEAD
package main

import "fmt"

func main() {
	count := 5

	for i := 0; i < count; i++ {
		for j := 0; j < i; j++ {
			fmt.Print(" ")
		}
		for k := 0; k < 2*(count-i)-1; k++ {
			fmt.Print("*")
		}
		fmt.Println()
	}

	for i := 1; i < count; i++ {
		for j := 0; j < count-i-1; j++ {
			fmt.Print(" ")
		}
		for k := 0; k < 2*i+1; k++ {
			fmt.Print("*")
		}
		fmt.Println()
	}
}
=======
package main

import "fmt"

func main() {
	count := 5

	for i := 0; i < count; i++ {
		for j := 0; j < i; j++ {
			fmt.Print(" ")
		}
		for k := 0; k < 2*(count-i)-1; k++ {
			fmt.Print("*")
		}
		fmt.Println()
	}

	for i := 1; i < count; i++ {
		for j := 0; j < count-i-1; j++ {
			fmt.Print(" ")
		}
		for k := 0; k < 2*i+1; k++ {
			fmt.Print("*")
		}
		fmt.Println()
	}
}
>>>>>>> cafade07fbbeb59d81988c592f2e8dc31697bbc3
