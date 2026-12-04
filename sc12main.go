package main

import "fmt"

type Mahasiswa struct {
	Nama string
	Umur int
}

// Method untuk mengubah nama mahasiswa
func (m *Mahasiswa) UbahNama(namaBaru string) {
	m.Nama = namaBaru
}

func main() {
	mhs := Mahasiswa{Nama: "Suci", Umur: 18}
	mhs.UbahNama("Ica")
	fmt.Println(mhs.Nama)
}
