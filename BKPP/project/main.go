package main

import "fmt"

func main() {
	// Seluruh tipe data dasar: int, float64, string, bool
	var primogem int
	var seed int = 73856093
	var pity5 int = 0
	var pity4 int = 0
	var totalPull int = 0
	var total5 int = 0
	var total4 int = 0
	var total3 int = 0

	var rate5 float64
	var rate4 float64 = 5.1
	var roll float64
	var persen5 float64

	var jawab string
	var buang string

	var valid bool = false
	var berjalan bool = true
	var punyaBintang5 bool = false

	fmt.Println("==============================================")
	fmt.Println("       SIMULASI GACHA GENSHIN SEDERHANA       ")
	fmt.Println("    Banner Karakter Bintang 5: Yae Miko       ")
	fmt.Println("==============================================")

	// Player hanya menginputkan Primogem saja (minimal 1600 untuk 10x spin)
	for !valid {
		fmt.Print("Masukkan jumlah Primogem (minimal 1600): ")
		_, err := fmt.Scan(&primogem)
		if err != nil {
			fmt.Scan(&buang)
			fmt.Println("Error: input harus berupa bilangan bulat!")
		} else if primogem < 1600 {
			fmt.Println("Error: Primogem minimal 1600 untuk melakukan 10x spin!")
		} else {
			valid = true
		}
	}

	// Acak awal (warm-up LCG) agar hasil lebih tersebar
	seed = (seed + primogem*37) % 2147483648
	if seed < 0 {
		seed = -seed
	}
	for w := 0; w < 10; w++ {
		seed = (seed*1103515245 + 12345) % 2147483648
		if seed < 0 {
			seed = -seed
		}
	}

	// Perulangan 10x spin
	for berjalan {
		primogem = primogem - 1600
		fmt.Println("\n--- Hasil 10x Wish ---")

		for i := 1; i <= 10; i++ {
			totalPull++
			pity5++
			pity4++

			// Sistem pity bintang 5 (base 0.6%, soft pity mulai 74, hard pity 90)
			if pity5 >= 90 {
				rate5 = 100.0
			} else if pity5 >= 74 {
				rate5 = 0.6 + float64(pity5-73)*6.0
				if rate5 > 100.0 {
					rate5 = 100.0
				}
			} else {
				rate5 = 0.6
			}

			// Generate angka acak menggunakan bit tinggi LCG (tanpa library)
			seed = (seed*1103515245 + 12345) % 2147483648
			if seed < 0 {
				seed = -seed
			}
			angkaAcak := (seed / 65536) % 32768
			roll = (float64(angkaAcak) / 32768.0) * 100.0

			var namaChar string
			var bintang int

			// Penentuan karakter bintang 3-5 (tanpa rate on / rate off)
			if pity5 >= 90 || roll < rate5 {
				bintang = 5
				namaChar = "Yae Miko"
				pity5 = 0
				total5++
				punyaBintang5 = true
			} else if pity4 >= 10 || roll < (rate5+rate4) {
				bintang = 4
				pity4 = 0
				total4++

				pilihChar := angkaAcak % 3
				if pilihChar == 0 {
					namaChar = "Bennett"
				} else if pilihChar == 1 {
					namaChar = "Xingqiu"
				} else {
					namaChar = "Xiangling"
				}
			} else {
				bintang = 3
				total3++

				pilihChar := angkaAcak % 3
				if pilihChar == 0 {
					namaChar = "Amber"
				} else if pilihChar == 1 {
					namaChar = "Kaeya"
				} else {
					namaChar = "Lisa"
				}
			}

			if bintang == 5 {
				fmt.Printf("[%d] ★★★★★ (Bintang 5) - %s  <-- SELAMAT!\n", i, namaChar)
			} else if bintang == 4 {
				fmt.Printf("[%d] ★★★★  (Bintang 4) - %s\n", i, namaChar)
			} else {
				fmt.Printf("[%d] ★★★   (Bintang 3) - %s\n", i, namaChar)
			}
		}

		fmt.Println("----------------------------------------------")
		fmt.Printf("Sisa Primogem : %d\n", primogem)
		fmt.Printf("Pity 5★       : %d / 90  |  Pity 4★ : %d / 10\n", pity5, pity4)

		if primogem < 1600 {
			fmt.Println("\nPrimogem tidak cukup untuk melakukan 10x spin lagi.")
			berjalan = false
		} else {
			var validJawab bool = false
			for !validJawab {
				fmt.Print("\nLanjut 10x Wish lagi? (y/n): ")
				fmt.Scan(&jawab)
				if jawab == "y" || jawab == "Y" {
					validJawab = true
				} else if jawab == "n" || jawab == "N" {
					validJawab = true
					berjalan = false
				} else {
					fmt.Println("Error: masukkan 'y' atau 'n'!")
				}
			}
		}
	}

	// Ringkasan akhir
	persen5 = (float64(total5) / float64(totalPull)) * 100.0
	fmt.Println("\n==============================================")
	fmt.Println("              RINGKASAN GACHA                 ")
	fmt.Println("==============================================")
	fmt.Println("Total Pull      :", totalPull)
	fmt.Println("Total Bintang 5 :", total5, "(Yae Miko)")
	fmt.Println("Total Bintang 4 :", total4)
	fmt.Println("Total Bintang 3 :", total3)
	fmt.Printf("Persentase 5★   : %.2f%%\n", persen5)
	fmt.Println("Sisa Primogem   :", primogem)
	if punyaBintang5 {
		fmt.Println("Status Banner   : Sudah mendapatkan Yae Miko!")
	} else {
		fmt.Println("Status Banner   : Belum mendapatkan Yae Miko.")
	}
	fmt.Println("==============================================")
}
