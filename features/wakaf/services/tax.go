package services

import (
	"fmt"
	"math"
)

// Daftar tarif biaya transaksi per metode pembayaran Midtrans.
// Nilai ini HARUS sinkron dengan daftar merchant di frontend
// (src/data/OptionMerchant.js), karena frontend hanya dipakai untuk
// menampilkan estimasi tax ke user, bukan sebagai sumber kebenaran.
//
// isPercentage=false -> Amount adalah nilai flat dalam Rupiah.
// isPercentage=true  -> Amount adalah persentase (mis. 0.007 = 0.7%)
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
	"gopay":      {Amount: 0.007, IsPercentage: true},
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
