package paymentgateway

import (
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"time"
	"wakaf/features/wakaf/domain"

	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"
)


func Midtrans(input domain.PayWakaf) (*snap.Response, string, error) {
	environment := os.Getenv("MIDTRANS_ENV")
	var midtransEnv midtrans.EnvironmentType
	// midtrans-go's EnvironmentType constants are Sandbox=1, Production=2
	// (not 0/1), so MIDTRANS_ENV=1 must map to midtrans.Production, not to
	// the raw value 1 (which is actually Sandbox).
	if environment == "1" {
		midtransEnv = midtrans.Production
	} else {
		midtransEnv = midtrans.Sandbox
	}

	// 1. Initiate Snap client
	var s = snap.Client{}
	s.New(os.Getenv("SERVER_KEY"), midtransEnv)
	// Use to midtrans.Production if you want Production Environment (accept real transaction).
	// Midtrans only allows alphanumeric characters and - _ ~ . in order_id.
	// The previous format ("02-Jan-06 15:04") included a space and a colon,
	// both disallowed, so every payment attempt was rejected with 400.
	var orderId = "ORDER-" + time.Now().Format("02-Jan-06-15-04-05") + "-" + fmt.Sprintf("%d", rand.Intn(1000000))

	// 2. Initiate Snap request param
	req := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  orderId,
			GrossAmt: int64(input.GrossAmount + input.Payment.Tax),
		},
		Items: &[]midtrans.ItemDetails{
			{
				Name: "Wakaf",
				Price: int64(input.GrossAmount),
				Qty: 1,
			},
			{
				Name: "Tax",
				Price: int64(input.Payment.Tax),
				Qty: 1,
			},
		},
		CustomerDetail: &midtrans.CustomerDetails{
			FName: input.Name,
			Email: input.Email,
		},
		EnabledPayments: []snap.SnapPaymentType{
			snap.SnapPaymentType(input.Payment.Merchant),
		},
	}

	// 3. Execute request create Snap transaction to Midtrans Snap API
	snapResp, err := s.CreateTransaction(req)
	if err != nil {
		return nil, "", err
	}
	return snapResp, orderId, nil
}

func DenyTransaction(input string) (string, error) {
	// Sandbox Environment : https://api.sandbox.midtrans.com
	// Production Environment : https://api.midtrans.com
	url := fmt.Sprintf("MIDTRANS_URL" +"/v2/%s/deny", input)

	req, _ := http.NewRequest("POST", url, nil)

	req.Header.Add("accept", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}

	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)

	return string(body), nil

}
