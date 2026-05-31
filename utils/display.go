package utils

import (
	"fmt"
	"tubes_bem_voting/models"
)

/*
Spesifikasi:
Menampilkan seluruh data kandidat dalam bentuk tabel.

Input:
- arr : array kandidat
- n   : jumlah data aktif

Output:
- Tampilan tabel kandidat di terminal
*/
func TampilkanKandidat(arr *[20]models.Kandidat, n int) {
	fmt.Println("\n===================================================")
	fmt.Println("             DAFTAR KANDIDAT BEM")
	fmt.Println("===================================================")
	fmt.Printf("%-10s %-25s %-10s\n", "No Urut", "Nama", "Suara")
	fmt.Println("---------------------------------------------------")

	i := 0
	for i < n {
		fmt.Printf("%-10d %-25s %-10d\n",
			arr[i].NoUrut,
			arr[i].Nama,
			arr[i].JumlahSuara)
		i++
	}

	if n == 0 {
		fmt.Println("Belum ada kandidat.")
	}

	fmt.Println("===================================================")
}
