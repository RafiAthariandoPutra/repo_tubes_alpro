package services

import (
	"fmt"
	"tubes_bem_voting/models"
)

/*
Menambahkan kandidat baru.
*/
func TambahKandidat(
	arr *[20]models.Kandidat,
	n *int,
	max int,
) {

	if *n < max {

		var no int
		var nama string

		fmt.Print("Masukkan Nomor Urut : ")
		fmt.Scan(&no)

		fmt.Print("Masukkan Nama       : ")
		fmt.Scan(&nama)

		arr[*n] = models.Kandidat{
			NoUrut:      no,
			Nama:        nama,
			JumlahSuara: 0,
		}

		*n++

		fmt.Println("\nKandidat berhasil ditambahkan.")

	} else {
		fmt.Println("\nKapasitas kandidat penuh.")
	}
}

/*
Menghapus kandidat berdasarkan nama.
*/
func HapusKandidat(
	arr *[20]models.Kandidat,
	n *int,
) {

	var nama string

	fmt.Print("Masukkan nama kandidat yang dihapus : ")
	fmt.Scan(&nama)

	idx := SequentialSearchNama(arr, *n, nama)

	if idx != -1 {

		i := idx

		for i < *n-1 {
			arr[i] = arr[i+1]
			i++
		}

		*n--

		fmt.Println("\nKandidat berhasil dihapus.")

	} else {
		fmt.Println("\nKandidat tidak ditemukan.")
	}
}
