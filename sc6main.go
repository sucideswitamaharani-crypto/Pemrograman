package main

import "fmt"

func main() {
	//Percabangan if - else if - else
	nilai := 80
	if nilai >= 95 {
		fmt.Println("Nilai A")
	} else if nilai >= 80 {
		fmt.Println("Nilai B")
	} else {
		fmt.Println("Nilai C atau di bawahnya")
	}

	//Percabangan switch
	hari := "Senin"
	switch hari {
	case "Senin":
		fmt.Println("Awal minggu")
	case "Sabtu", "Minggu":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Hari biasa")
	}

	//Perulangan for standar
	fmt.Println("--- Loop standar ---")
	for i := 0; i < 5; i++ {
		fmt.Println(i) // Mencetak 0 sampai 4
	}

	//Perulangan tanpa batas (infinite loop) dengan break
	fmt.Println("--- Infinite loop ---")
	for {
		fmt.Println("Terus jalan...")
		break
	}

	//Perulangan for-range untuk slice/array
	angka := []int{1, 2, 3, 4}

	fmt.Println("--- Range dengan index & value ---")
	for index, value := range angka {
		fmt.Println("Index:", index, "Value:", value)
	}

	fmt.Println("--- Range hanya value (mengabaikan index) ---")
	for _, value := range angka {
		fmt.Println("Value:", value)
	}
}
