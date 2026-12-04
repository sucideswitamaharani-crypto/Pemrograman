package main

import "fmt"

// Function tanpa parameter dan tanpa nilai balik
func sapa() {
	fmt.Println("Halo! Selamat belajar Function di Golang.")
}

// Function dengan parameter dan satu nilai balik (return value)
func luasPersegiPanjang(panjang int, lebar int) int {
	return panjang * lebar
}

// Function dengan multiple return values (sangat umum di Go)
func hitungStatistik(a int, b int) (int, int) {
	jumlah := a + b
	selisih := a - b
	return jumlah, selisih
}

// Variadic function (menerima jumlah argumen bebas dengan tipe yang sama)
func totalAngka(angka ...int) int {
	total := 0
	for _, nilai := range angka {
		total += nilai
	}
	return total
}

func main() {
	// Memanggil function tanpa return
	sapa()

	// Memanggil function dengan satu return
	luas := luasPersegiPanjang(10, 5)
	fmt.Println("Luas persegi panjang:", luas)

	// Memanggil function dengan dua return
	jumlah, selisih := hitungStatistik(20, 8)
	fmt.Printf("Jumlah: %d, Selisih: %d\n", jumlah, selisih)

	// Jika hanya butuh satu nilai balik, pakai '_' untuk mengabaikan yang lain
	hanyaJumlah, _ := hitungStatistik(20, 8)
	fmt.Println("Hanya jumlah:", hanyaJumlah)

	// Memanggil variadic function
	fmt.Println("Total:", totalAngka(2, 4, 6, 8))
}