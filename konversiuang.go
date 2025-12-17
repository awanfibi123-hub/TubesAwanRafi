package main

import "fmt"

func main() {
	// Variabel STRING - untuk menyimpan teks

	// Variabel INT - untuk menyimpan angka bulat
	var pilihan int

	// Variabel FLOAT - untuk menyimpan angka desimal
	var kurs float64 = 15700.0 // 1 Dollar = 15.700 Rupiah
	var jumlah float64
	var hasil float64

	// Variabel BOOL - untuk menyimpan nilai benar/salah
	var lanjut bool = true

	// Tampilkan judul program
	fmt.Println("================================")
	fmt.Println("PROGRAM KONVERSI MATA UANG")
	fmt.Println("================================")
	fmt.Println("Kurs: 1 Dollar = Rp", kurs)
	fmt.Println()

	// Program akan terus berjalan selama lanjut = true
	for lanjut {
		// Tampilkan menu
		fmt.Println("Menu:")
		fmt.Println("1. Rupiah ke Dollar")
		fmt.Println("2. Dollar ke Rupiah")
		fmt.Println("3. Keluar")
		fmt.Print("Pilih menu (1/2/3): ")
		fmt.Scanln(&pilihan)

		// Proses berdasarkan pilihan
		if pilihan == 1 {
			// Konversi Rupiah ke Dollar
			fmt.Print("Masukkan jumlah Rupiah: Rp ")
			fmt.Scanln(&jumlah)

			hasil = jumlah / kurs

			fmt.Println("Hasil: Rp", jumlah, "=", hasil, "Dollar")
			fmt.Println()

		} else if pilihan == 2 {
			// Konversi Dollar ke Rupiah
			fmt.Print("Masukkan jumlah Dollar: $ ")
			fmt.Scanln(&jumlah)

			hasil = jumlah * kurs

			fmt.Println("Hasil: $", jumlah, "= Rp", hasil)
			fmt.Println()

		} else if pilihan == 3 {
			// Keluar dari program
			lanjut = false
			fmt.Println("Terima kasih!")

		} else {
			// Pilihan salah
			fmt.Println("Pilihan tidak valid!")
			fmt.Println()
		}
	}

	fmt.Println("================================")
}
