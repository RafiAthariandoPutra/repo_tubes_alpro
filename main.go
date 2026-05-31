package main

import (
	"fmt"
	"tubes_bem_voting/data"
	"tubes_bem_voting/services"
	"tubes_bem_voting/utils"
)

func main() {

	running := true

	for running {

		var pilihan int

		fmt.Println("\n================================================")
		fmt.Println("      APLIKASI VOTING KETUA BEM - CLI")
		fmt.Println("================================================")
		fmt.Println("1. Kelola Kandidat")
		fmt.Println("2. Lihat Daftar Kandidat")
		fmt.Println("3. Berikan Suara")
		fmt.Println("4. Hasil Voting (Sort No Urut)")
		fmt.Println("5. Hasil Voting (Sort Jumlah Suara)")
		fmt.Println("6. Statistik & Pemenang")
		fmt.Println("7. Keluar")
		fmt.Println("================================================")

		fmt.Print("Pilih menu : ")
		fmt.Scan(&pilihan)

		switch pilihan {

		case 1:

			var sub int

			fmt.Println("\n===== KELOLA KANDIDAT =====")
			fmt.Println("1. Tambah Kandidat")
			fmt.Println("2. Hapus Kandidat")

			fmt.Print("Pilih : ")
			fmt.Scan(&sub)

			if sub == 1 {

				services.TambahKandidat(
					&data.DataKandidat,
					&data.N,
					data.MAX_KANDIDAT,
				)

				services.SelectionSortNoUrut(
					&data.DataKandidat,
					data.N,
					true,
				)

			} else if sub == 2 {

				services.HapusKandidat(
					&data.DataKandidat,
					&data.N,
				)
			}

		case 2:

			utils.TampilkanKandidat(
				&data.DataKandidat,
				data.N,
			)

		case 3:

			services.SelectionSortNoUrut(
				&data.DataKandidat,
				data.N,
				true,
			)

			services.Voting(
				&data.DataKandidat,
				data.N,
			)

		case 4:

			var mode int

			fmt.Println("\n1. Ascending")
			fmt.Println("2. Descending")

			fmt.Print("Pilih mode : ")
			fmt.Scan(&mode)

			if mode == 1 {

				services.SelectionSortNoUrut(
					&data.DataKandidat,
					data.N,
					true,
				)

			} else {

				services.SelectionSortNoUrut(
					&data.DataKandidat,
					data.N,
					false,
				)
			}

			utils.TampilkanKandidat(
				&data.DataKandidat,
				data.N,
			)

		case 5:

			var mode int

			fmt.Println("\n1. Ascending")
			fmt.Println("2. Descending")

			fmt.Print("Pilih mode : ")
			fmt.Scan(&mode)

			if mode == 1 {

				services.InsertionSortJumlahSuara(
					&data.DataKandidat,
					data.N,
					true,
				)

			} else {

				services.InsertionSortJumlahSuara(
					&data.DataKandidat,
					data.N,
					false,
				)
			}

			utils.TampilkanKandidat(
				&data.DataKandidat,
				data.N,
			)

		case 6:

			services.TentukanPemenang(
				&data.DataKandidat,
				data.N,
			)

		case 7:

			running = false

			fmt.Println("\nTerima kasih telah menggunakan aplikasi.")

		default:
			fmt.Println("\nMenu tidak valid.")
		}
	}
}
