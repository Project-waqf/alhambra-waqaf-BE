package services

import (
	"fmt"
	"math"
)

// Daftar tarif biaya transaksi per metode pembayaran, disesuaikan
// dengan harga resmi Midtrans per halaman https://midtrans.com/pricing
// (dicek 2026-12-02):
//   - Virtual Account (BRI, BNI, Mandiri/echannel, Permata): Rp4.000/transaksi,
//     belum termasuk PPN 11% -> Rp4.000 x 1.11 = Rp4.440.
//   - GoPay: 2% per transaksi, PPN sudah termasuk di angka ini.
//   - QRIS ("other_qris" di Snap enabled_payments): 0.7% per transaksi.
//
// Nilai ini HARUS sinkron dengan daftar merchant di frontend
// (src/data/OptionMerchant.js), karena frontend hanya dipakai untuk
// menampilkan estimasi tax ke user, bukan sebagai sumber kebenaran.
//
// isPercentage=false -> Amount adalah nilai flat dalam Rupiah.
// isPercentage=true  -> Amount adalah persentase (mis. 0.02 = 2%)
// dari nilai wakaf (GrossAmount), dibulatkan ke bawah.
type merchantTax struct {
	Amount       float64
	IsPercentage bool
}

var merchantTaxTable = map[string]merchantTax{
	"bri_va":     {Amount: 4440, IsPercentage: false},
	"bni_va":     {Amount: 4440, IsPercentage: false},
	"echannel":   {Amount: 4440, IsPercentage: false}, // Mandiri VA
	"permata_va": {Amount: 4440, IsPercentage: false},
	"gopay":      {Amount: 0.02, IsPercentage: true}, // sebelumnya salah ditulis 0.7%, padahal 0.7% adalah tarif QRIS
	"other_qris": {Amount: 0.007, IsPercentage: true},
}

// CalculateTax menghitung ulang biaya transaksi di sisi server
// berdasarkan merchant dan nilai wakaf, tanpa mempercayai nilai tax
// yang dikirim dari client. Mengembalikan error kalau merchant tidak
// dikenali, supaya payment ditolak lebih awal daripada memakai tax 0.
func CalculateTax(merchant string, grossAmount int) (int, error) {
	rate, ok := merchantTaxTable[merchant]
	if !ok {
		return 0, fmt.Errorf("metode pembayaran tidak dikenali: %s", merchant)
	}

	if !rate.IsPercentage {
		return int(rate.Amount), nil
	}

	return int(math.Floor(float64(grossAmount) * rate.Amount)), nil
}
