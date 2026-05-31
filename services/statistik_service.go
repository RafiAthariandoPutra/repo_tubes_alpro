package services

import (
	"fmt"
	"tubes_bem_voting/models"
)

/*
Fungsi rekursif menghitung total suara.
*/
func TotalSuaraRekursif(
	arr *[20]models.Kandidat,
	idx int,
) int {

	if idx < 0 {
		return 0
	}

	return arr[idx].JumlahSuara +
		TotalSuaraRekursif(arr, idx-1)
}

/*
Menentukan pemenang voting.
*/
func TentukanPemenang(
	arr *[20]models.Kandidat,
	n int,
) {

	if n == 0 {

		fmt.Println("\nBelum ada kandidat.")
		return
	}

	maxIdx := 0

	i := 1

	for i < n {

		if arr[i].JumlahSuara >
			arr[maxIdx].JumlahSuara {

			maxIdx = i
		}

		i++
	}

	total := TotalSuaraRekursif(arr, n-1)

	fmt.Println("\n====================================")
	fmt.Println("       STATISTIK VOTING")
	fmt.Println("====================================")
	fmt.Println("Total Seluruh Suara :", total)

	fmt.Println("\nPemenang Ketua BEM:")
	fmt.Println("------------------------------------")
	fmt.Println("Nama  :", arr[maxIdx].Nama)
	fmt.Println("No    :", arr[maxIdx].NoUrut)
	fmt.Println("Suara :", arr[maxIdx].JumlahSuara)
	fmt.Println("====================================")
}
