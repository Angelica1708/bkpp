package main

import "fmt"

func main() {
	var nama string
	var kelasIndex byte
	var kelasInput string
	var nilaiTugas int
	var nilaiUjian, rataRata float64
	var statusLulus bool
	var rataTertinggi float64 = -1
	var namaTertinggi string
	var ulang string = "y"

	for ulang == "y" || ulang == "Y" {
		fmt.Println("\n---------------------------------------------")
		fmt.Println("     Program Penentu Kelulusan Mahasiswa")
		fmt.Println("-----------------------------------------------")

		fmt.Print("Masukkan nama mahasiswa: ")
		fmt.Scan(&nama)

		fmt.Print("Masukkan kelas (A/B/C):")
		fmt.Scan(&kelasInput)
		kelasIndex = kelasInput[0]

		for kelasIndex != 'A' && kelasIndex != 'B' && kelasIndex != 'C' {
			fmt.Print("Input tidak valid! Masukkan kelas (A/B/C): ")
			fmt.Scan(&kelasInput)
			kelasIndex = kelasInput[0]
		}

		fmt.Print("Masukkan nilai tugas: ")
		fmt.Scan(&nilaiTugas)

		for nilaiTugas < 0 || nilaiTugas > 100 {
			fmt.Print("Input tidak valid! Masukkan nilai Tugas: ")
			fmt.Scan(&nilaiTugas)
		}

		fmt.Print("Masukkan nilai ujian (desimal): ")
		fmt.Scan(&nilaiUjian)

		for nilaiUjian < 0 || nilaiUjian > 100 {
			fmt.Print("Input tidak valid! Masukkan nilai ujian (desimal): ")
			fmt.Scan(&nilaiUjian)
		}

		rataRata = (0.4 * float64(nilaiTugas)) + (0.6 * nilaiUjian)

		if rataRata > rataTertinggi {
			rataTertinggi = rataRata
			namaTertinggi = nama
		}

		if rataRata >= 75 {
			statusLulus = true
		} else {
			statusLulus = false
		}

		fmt.Println("\n------- Hasil ----------")
		fmt.Println("Nama mahasiswa: ", nama)
		fmt.Printf("Kelas: %c\n", kelasIndex)
		fmt.Println("Nilai rata-rata: ", rataRata)

		if statusLulus {
			fmt.Println("Status kelulusan: LULUS")
		} else {
			fmt.Println("Status kelulusan: TIDAK LULUS")
		}

		fmt.Print("\n Input data lain? (y/n): ")
		fmt.Scan(&ulang)

		for ulang != "y" && ulang != "Y" && ulang != "n" && ulang != "N" {
			fmt.Print("Input tidak valid! Masukkan (y/n): ")
			fmt.Scan(&ulang)
		}

	}

	fmt.Println("------- Peringkat -------")
	if rataTertinggi >= 0 {
		fmt.Println("Rata-rata tertinggi: ", rataTertinggi)
		fmt.Println("Diraih oleh: ", namaTertinggi)
	}

	fmt.Println("Program selesai. Terima kasih!!")
}
