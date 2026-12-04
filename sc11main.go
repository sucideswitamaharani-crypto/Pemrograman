package main

import "fmt"

type Mahasiswa struct {
	Nama    string
	Jurusan string
	Umur    int
	Aktif   bool
}

func main() {
	mhs1 := Mahasiswa{
		Nama:    "Suci",
		Jurusan: "Sistem informasi",
		Umur:    18,
		Aktif:   true,
	}

	fmt.Println("Nama:", mhs1.Nama)
	fmt.Println("Jurusan:", mhs1.Jurusan)
	mhs1.Umur = 19
	fmt.Println("Umur baru:", mhs1.Umur)

	mhs2 := Mahasiswa{"Adnan", "Statistika", 20, true}
	fmt.Println("\nMahasiswa 2:", mhs2)

	daftarMahasiswa := []Mahasiswa{
		mhs1,
		mhs2,
		{Nama: "Ica", Jurusan: "Pendidikan B.inggris", Umur: 18, Aktif: true},
	}

	fmt.Println("\n--- Daftar Mahasiswa ---")
	for i, m := range daftarMahasiswa {
		fmt.Printf("%d. %s (%s) - %d tahun\n", i+1, m.Nama, m.Jurusan, m.Umur)
	}
}
