package services

import (
	"fmt"
	"tubes_bem_voting/models"
)

/*
Melakukan voting menggunakan Binary Search.
*/
func Voting(
	arr *[20]models.Kandidat,
	n int,
) {

	var no int

	fmt.Print("Masukkan nomor urut kandidat : ")
	fmt.Scan(&no)

	idx := BinarySearchNoUrut(arr, n, no)

	if idx != -1 {

		arr[idx].JumlahSuara++

		fmt.Println("\nVoting berhasil.")

	} else {
		fmt.Println("\nKandidat tidak ditemukan.")
	}
}
