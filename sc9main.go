package main

import "fmt"

func ubahNilaiBiasa(angka int) {
	angka = 999
}
func ubahNilaiPointer(angka *int) {
	*angka = 999
}

func main() {
	x := 10
	ptr := &x

	fmt.Println("Nilai awal x:", x)
	fmt.Println("Alamat memori x (&x):", ptr)
	fmt.Println("Nilai yang ditunjuk *ptr:", *ptr)

	*ptr = 50
	fmt.Println("Nilai x setelah *ptr = 50:", x)

	ubahNilaiBiasa(x)
	fmt.Println("Setelah ubahNilaiBiasa(x):", x)

	ubahNilaiPointer(&x)
	fmt.Println("Setelah ubahNilaiPointer(&x):", x)
}
