package main

import "fmt"

func main() {
	var primogem int
	var pity5, pity4 int
	var totalPull, total5, total4, total3 int
	var rate5, roll float64
	var jawab, buang string
	var punyaYae bool

	fmt.Println("Simulasi Gacha Genshin (Banner: Yae Miko)")

	for primogem < 1600 {
		fmt.Print("Masukkan Primogem (min 1600): ")
		_, err := fmt.Scan(&primogem)
		if err != nil {
			fmt.Scan(&buang)
			fmt.Println("Input harus berupa angka.")
		} else if primogem < 1600 {
			fmt.Println("Primogem minimal 1600.")
		}
	}

	seed := (73856093 + primogem*37) % 2147483648

	for primogem >= 1600 {
		primogem -= 1600
		fmt.Println("\nHasil 10x Wish:")

		for i := 1; i <= 10; i++ {
			totalPull++
			pity5++
			pity4++

			rate5 = 0.6
			if pity5 >= 90 {
				rate5 = 100.0
			} else if pity5 >= 74 {
				rate5 = 0.6 + float64(pity5-73)*6.0
			}

			seed = (seed*1103515245 + 12345) % 2147483648
			angka := (seed / 65536) % 32768
			roll = (float64(angka) / 32768.0) * 100.0

			if pity5 >= 90 || roll < rate5 {
				pity5 = 0
				total5++
				punyaYae = true
				fmt.Printf("%d. BINTANG 5 - YAE MIKO \n", i)
			} else if pity4 >= 10 || roll < rate5+5.1 {
				pity4 = 0
				total4++
				nama := "Xiangling"
				if angka%3 == 0 {
					nama = "Bennett"
				} else if angka%3 == 1 {
					nama = "Xingqiu"
				}
				fmt.Printf("%d. Bintang 4 - %s\n", i, nama)
			} else {
				total3++
				nama := "Lisa"
				if angka%3 == 0 {
					nama = "Amber"
				} else if angka%3 == 1 {
					nama = "Kaeya"
				}
				fmt.Printf("%d. Bintang 3 - %s\n", i, nama)
			}
		}

		fmt.Printf("Sisa Primogem: %d | Pity 5: %d/90 | Pity 4: %d/10\n", primogem, pity5, pity4)

		if primogem < 1600 {
			fmt.Println("Primogem tidak cukup untuk 10x wish lagi.")
			break
		}

		fmt.Print("Lanjut 10x wish lagi? (y/n): ")
		fmt.Scan(&jawab)
		if jawab != "y" && jawab != "Y" {
			break
		}
	}

	fmt.Println("\nRingkasan:")
	fmt.Printf("Total Pull: %d \n", totalPull)
	fmt.Printf("Sisa Primogem: %d\n", primogem)
	if punyaYae {
		fmt.Println("Status: Dapat Yae Miko")
	} else {
		fmt.Println("Status: Belum dapat Yae Miko")
	}
}
