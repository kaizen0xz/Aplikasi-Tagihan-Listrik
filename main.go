package main

import "fmt"

func main() {
	// Tarif simulasi proyek.
	tarifDasar := 2000
	tarifTingkat2 := tarifDasar + (tarifDasar*10)/100
	hitungLagi := "y"

	// Mengulang perhitungan selama pengguna memasukkan "y".
	for hitungLagi == "y" {
		var namaPelanggan string
		var golonganInput string
		var golongan rune
		var pemakaian float64
		var jawabanTerlambat string
		var terlambat bool
		var biayaListrik, subsidi, denda, totalTagihan float64

		fmt.Println("================================")
		fmt.Println("     APLIKASI TAGIHAN LISTRIK")
		fmt.Println("================================")

		fmt.Print("Masukkan nama pelanggan (satu kata): ")
		fmt.Scan(&namaPelanggan)
		fmt.Println("Nama pelanggan:", namaPelanggan)

		fmt.Print("Pilih golongan (S. Subsidi / N. Non-Subsidi): ")
		fmt.Scan(&golonganInput)

		// Mengubah input satu karakter menjadi rune.
		if golonganInput == "S" {
			golongan = 'S'
		} else if golonganInput == "N" {
			golongan = 'N'
		} else {
			golongan = 0
		}

		if golongan == 'S' || golongan == 'N' {
			if golongan == 'S' {
				fmt.Println("Golongan Subsidi - Potongan 20%")
			} else {
				fmt.Println("Golongan Non-Subsidi - Tanpa potongan")
			}

			fmt.Printf("Tarif dasar: Rp%d/kWh\n", tarifDasar)
			fmt.Printf("Tarif tingkat 2: Rp%d/kWh\n", tarifTingkat2)
			fmt.Print("Masukkan pemakaian listrik (kWh): ")
			fmt.Scan(&pemakaian)

			if pemakaian >= 0 {
				if pemakaian <= 100 {
					biayaListrik = pemakaian * float64(tarifDasar)
					fmt.Printf("Tingkat 1: %.2f kWh\n", pemakaian)
					fmt.Printf("Biaya tingkat 1: Rp%.0f\n", biayaListrik)
				} else {
					biayaTingkat1 := 100 * float64(tarifDasar)
					pemakaianTingkat2 := pemakaian - 100
					biayaTingkat2 := pemakaianTingkat2 * float64(tarifTingkat2)
					biayaListrik = biayaTingkat1 + biayaTingkat2

					fmt.Println("Tingkat 1: 100 kWh")
					fmt.Printf("Biaya tingkat 1: Rp%.0f\n", biayaTingkat1)
					fmt.Printf("Tingkat 2: %.2f kWh\n", pemakaianTingkat2)
					fmt.Printf("Biaya tingkat 2: Rp%.0f\n", biayaTingkat2)
				}

				fmt.Printf("Total biaya listrik: Rp%.0f\n", biayaListrik)

				if golongan == 'S' {
					subsidi = biayaListrik * 20 / 100
				} else {
					subsidi = 0
				}

				totalTagihan = biayaListrik - subsidi
				fmt.Printf("Subsidi: Rp%.0f\n", subsidi)
				fmt.Printf("Tagihan setelah subsidi: Rp%.0f\n", totalTagihan)

				fmt.Print("Apakah terlambat membayar? (y/n): ")
				fmt.Scan(&jawabanTerlambat)

				if jawabanTerlambat == "y" || jawabanTerlambat == "Y" {
					terlambat = true
				} else {
					terlambat = false
				}

				if terlambat {
					denda = totalTagihan * 5 / 100
					fmt.Printf("Status: Terlambat - Denda 5%%: Rp%.0f\n", denda)
				} else {
					denda = 0
					fmt.Println("Status: Tidak terlambat - Denda: Rp0")
				}

				totalTagihan = totalTagihan + denda

				fmt.Println("================================")
				fmt.Println("          RINCIAN TAGIHAN")
				fmt.Println("================================")
				fmt.Printf("Pelanggan: %s | Golongan: %c\n", namaPelanggan, golongan)
				fmt.Printf("Pemakaian: %.2f kWh\n", pemakaian)
				fmt.Printf("Biaya listrik: Rp%.0f\n", biayaListrik)
				fmt.Printf("Subsidi: Rp%.0f | Denda: Rp%.0f\n", subsidi, denda)
				fmt.Printf("TOTAL TAGIHAN: Rp%.0f\n", totalTagihan)
				fmt.Println("================================")
			} else {
				fmt.Println("Pemakaian listrik tidak valid!")
			}
		} else {
			fmt.Println("Golongan pelanggan tidak valid!")
		}

		fmt.Print("Hitung pelanggan lain? (y/n): ")
		fmt.Scan(&hitungLagi)
	}

	fmt.Println("Terima kasih telah menggunakan aplikasi!")
}
