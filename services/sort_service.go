package services

import "tubes_bem_voting/models"

/*
   Selection Sort berdasarkan NoUrut.

   asc = true  -> ascending
   asc = false -> descending
*/
func SelectionSortNoUrut(
	arr *[20]models.Kandidat,
	n int,
	asc bool,
) {

	i := 0

	for i < n-1 {

		idx := i
		j := i + 1

		for j < n {

			if asc {

				if arr[j].NoUrut < arr[idx].NoUrut {
					idx = j
				}

			} else {

				if arr[j].NoUrut > arr[idx].NoUrut {
					idx = j
				}
			}

			j++
		}

		temp := arr[i]
		arr[i] = arr[idx]
		arr[idx] = temp

		i++
	}
}

/*
   Insertion Sort berdasarkan JumlahSuara.

   asc = true  -> ascending
   asc = false -> descending
*/
func InsertionSortJumlahSuara(
	arr *[20]models.Kandidat,
	n int,
	asc bool,
) {

	i := 1

	for i < n {

		key := arr[i]
		j := i - 1

		if asc {

			for j >= 0 && arr[j].JumlahSuara > key.JumlahSuara {
				arr[j+1] = arr[j]
				j--
			}

		} else {

			for j >= 0 && arr[j].JumlahSuara < key.JumlahSuara {
				arr[j+1] = arr[j]
				j--
			}
		}

		arr[j+1] = key

		i++
	}
}
