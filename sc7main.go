package main

import "fmt"

func main() {
	// IF / ELSE IF / ELSE
	nilai := 85

	if nilai >= 85 {
		fmt.Println("Predikat: A")
	} else if nilai >= 70 {
		fmt.Println("Predikat: B")
	} else {
		fmt.Println("Predikat: C")
	}
	if selisih := 100 - nilai; selisih <= 15 {
		fmt.Printf("Hampir sempurna! Kurang %d poin lagi.\n", selisih)
	}

	// SWITCH
	hari := 3

	switch hari {
	case 1:
		fmt.Println("Hari Senin")
	case 2:
		fmt.Println("Hari Selasa")
	case 3:
		fmt.Println("Hari Rabu")
	default:
		fmt.Println("Hari lainnya")
	}

	fmt.Println("--- Loop 1 sampai 5 ---")
	for i := 1; i <= 5; i++ {
		if i == 3 {
			continue // lewati angka 3
		}
		fmt.Println("Angka:", i)
	}
	
	hitungMundur := 3
	fmt.Println("--- Hitung mundur ---")
	for hitungMundur > 0 {
		fmt.Println(hitungMundur)
		hitungMundur--
	}
}
