package weixin

import (
	"encoding/json/v2"
	"testing"

	"github.com/wechatpay-apiv3/wechatpay-go/services/refunddomestic"
	"github.com/xgfone/go-payment-driver-weixin/wechat/services/refundglobal"
	"github.com/xgfone/go-payment-driver/driver"
)

func TestDomesticRefundAmount(t *testing.T) {
	for _, tc := range []struct {
		name     string
		amount   string
		want     int64
		currency string
	}{
		{name: "full with coupons", amount: `{"total":1234,"refund":1234,"payer_total":1000,"payer_refund":1000,"currency":"CNY"}`, want: 1234, currency: "CNY"},
		{name: "partial", amount: `{"total":1234,"refund":500,"payer_refund":400,"currency":"CNY"}`, want: 500, currency: "CNY"},
		{name: "missing amount", amount: `null`},
		{name: "missing refund", amount: `{"total":1234,"currency":"CNY"}`, currency: "CNY"},
		{name: "missing currency", amount: `{"refund":1234}`, want: 1234},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := `{"out_trade_no":"order-1","out_refund_no":"refund-1","status":"SUCCESS","amount":` + tc.amount + `}`
			var response refunddomestic.Refund
			if err := json.Unmarshal([]byte(data), &response); err != nil {
				t.Fatal(err)
			}
			info := (&_Driver{}).parseRefundRequest(&response)
			if info.RefundAmount != tc.want || info.RefundCurrency != tc.currency ||
				info.TaskStatus != driver.TaskStatusSuccess {
				t.Fatalf("parsed refund = %+v", info)
			}
		})
	}
}

func TestGlobalRefundAmount(t *testing.T) {
	for _, tc := range []struct {
		name     string
		amount   string
		want     int64
		currency string
	}{
		{name: "original currency", amount: `{"refund":1234,"currency":"USD","payer_refund":8800,"payer_currency":"CNY","settlement_refund":1200,"settlement_currency":"USD"}`, want: 1234, currency: "USD"},
		{name: "partial", amount: `{"refund":500,"currency":"USD"}`, want: 500, currency: "USD"},
		{name: "missing amount", amount: `null`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := `{"refund_id":"channel-refund-1","out_trade_no":"order-1","out_refund_no":"refund-1","refund_status":"SUCCESS","amount":` + tc.amount + `}`
			var response refundglobal.Refund
			if err := json.Unmarshal([]byte(data), &response); err != nil {
				t.Fatal(err)
			}
			info := (&_WechatDriver{}).parseRefundRequest(&response)
			if info.RefundAmount != tc.want || info.RefundCurrency != tc.currency ||
				info.TaskStatus != driver.TaskStatusSuccess {
				t.Fatalf("parsed refund = %+v", info)
			}
		})
	}
}
