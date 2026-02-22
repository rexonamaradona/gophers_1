package kalkulator

import (
	"fmt"

	"github.com/fatih/color"
)

func HitungTransaksi() {
	var harga int
	var uang int

	fmt.Print("Harga Barang: ")
	fmt.Scanln(&harga)

	fmt.Print("Uang Anda: ")
	fmt.Scanln(&uang)

	if uang < harga {
		kurang := harga - uang
		color.Red("[SISTEM]: Transaksi Ditolak! Uang Anda Kurang %d", kurang)
	} else {
		kembali := uang - harga
		color.Green("[SISTEM]: Transaksi Berhasil. Kembalian Uang Anda %d", kembali)
	}
}
