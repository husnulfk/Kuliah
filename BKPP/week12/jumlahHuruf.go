<<<<<<< HEAD
package main

import "fmt"

func main() {
	var kata string
	var ch byte
	fmt.Scan(&kata)

	vokal := 0
	konsonan := 0

	for i := 0; i < len(kata) && kata[i] != '.'; i++ {
		ch = kata[i]
		if ch == 'a' || ch == 'i' || ch == 'u' || ch == 'e' || ch == 'o' {
			vokal++
		} else {
			konsonan++
		}
	}

	fmt.Println(vokal, konsonan)
}
=======
package main

import "fmt"

func main() {
	var kata string
	var ch byte
	fmt.Scan(&kata)

	vokal := 0
	konsonan := 0

	for i := 0; i < len(kata) && kata[i] != '.'; i++ {
		ch = kata[i]
		if ch == 'a' || ch == 'i' || ch == 'u' || ch == 'e' || ch == 'o' {
			vokal++
		} else {
			konsonan++
		}
	}

	fmt.Println(vokal, konsonan)
}
>>>>>>> cafade07fbbeb59d81988c592f2e8dc31697bbc3
