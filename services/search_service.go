package services

import "tubes_bem_voting/models"

/*
   Sequential Search berdasarkan Nama.

   Menggunakan flag boolean tanpa break.
*/
func SequentialSearchNama(
	arr *[20]models.Kandidat,
	n int,
	nama string,
) int {

	i := 0
	idx := -1
	found := false

	for i < n && !found {

		if arr[i].Nama == nama {
			idx = i
			found = true
		}

		i++
	}

	return idx
}

/*
   Binary Search berdasarkan NoUrut.

   Loop dihentikan menggunakan kondisi boolean found,
   bukan menggunakan break.
*/
func BinarySearchNoUrut(
	arr *[20]models.Kandidat,
	n int,
	target int,
) int {

	left := 0
	right := n - 1

	found := false
	idx := -1

	for left <= right && !found {

		mid := (left + right) / 2

		if arr[mid].NoUrut == target {
			idx = mid
			found = true
		} else if target < arr[mid].NoUrut {
			right = mid - 1
		} else {
			left = mid + 1
		}
	}

	return idx
}
