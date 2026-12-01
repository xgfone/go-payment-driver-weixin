// Copyright 2026 xgfone
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package weixin

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/core/notify"
	"github.com/xgfone/go-payment-driver-weixin/wechat/services/payments"
	"github.com/xgfone/go-payment-driver-weixin/wechat/services/refundglobal"
	"github.com/xgfone/go-payment-driver/builder"
	"github.com/xgfone/go-payment-driver/driver"
	"github.com/xgfone/go-toolkit/runtimex"
)

var ErrUnsupportedCurrency = errors.New("unsupported currency")

const TypeWechat = "wechat"

var WechatCurrencies = []string{"CNY", "USD", "HKD", "EUR", "GBP", "JPY", "THB"}

func registerWechatBuilder(scene string, newf func(_WechatDriver) (driver.Driver, error)) {
	var linktype driver.LinkType
	switch scene {
	case "native":
		linktype = driver.LinkTypeCodeUrl
	}

	metadata := driver.NewMetadata(TypeWechat, scene).WithLinkType(linktype).WithCurrencies(WechatCurrencies...)
	builder.Register(builder.New(func(b builder.Builder, c Config) (driver.Driver, error) {
		d, err := newDriver(c, b)
		if err != nil {
			return nil, err
		}
		return newf(_WechatDriver(d))
	}, metadata))
}

type _WechatDriver _Driver

func (d *_WechatDriver) checkConfig() (err error) {
	if d.config.MCCode == "" {
		return errors.New("wechat: missing MCCode")
	}
	return
}

func (d *_WechatDriver) checkConfigStore() (err error) {
	if d.config.StoreName == "" {
		return errors.New("wechat_h5: missing StoreName")
	}
	if d.config.StoreAddr == "" {
		return errors.New("wechat_h5: missing StoreAddr")
	}
	return
}

func (d *_WechatDriver) CheckCreatePaymentRequest(r *driver.CreatePaymentRequest) (err error) {
	if r.Share && r.PaymentAmount < 10 {
		return driver.ErrTooSmallPaymentAmount
	}

	r.PaymentCurrency = cmp.Or(r.PaymentCurrency, defaultCurrency)
	if !slices.Contains(d.metadata.Currencies, r.PaymentCurrency) {
		return ErrUnsupportedCurrency
	}

	return
}

func (d *_WechatDriver) Metadata() driver.Metadata {
	return d.metadata
}

func (d *_WechatDriver) QueryPayment(ctx context.Context, req driver.QueryPaymentRequest) (
	info driver.PaymentInfo, ok bool, err error) {

	svc := payments.TransactionsApiService{Client: d.client}
	resp, result, err := svc.QueryOrderByOutTradeNo(ctx, payments.QueryOrderByOutTradeNoRequest{
		OutTradeNo: &req.PaymentId,
		Mchid:      core.String(d.config.Mchid),
	})

	if result != nil && result.Response != nil {
		defer result.Response.Body.Close() //nolint:errcheck
	}

	switch e := err.(type) {
	case nil:
	case *core.APIError:
		if e.StatusCode == 404 {
			err = nil
		}
		return
	default:
		return
	}

	info = d.parsePayRequest(resp)
	ok = true

	return
}

// If has paid, return driver.ErrPaid.
// If the payment has been canceled or closed, return nil.
func (d *_WechatDriver) CancelPayment(ctx context.Context, req driver.CancelPaymentRequest) (err error) {
	svc := payments.TransactionsApiService{Client: d.client}
	result, err := svc.CloseOrder(ctx, payments.CloseOrderRequest{
		OutTradeNo: &req.PaymentId,
		Mchid:      new(d.config.Mchid),
	})
	if result != nil && result.Response != nil {
		_ = result.Response.Body.Close()
	}

	if err != nil {
		if e, ok := err.(*core.APIError); ok {
			if e.StatusCode == 400 && strings.Contains(e.Message, "已支付") {
				return driver.ErrPaid
			}
		}
	}
	return
}

// If the payment has been fully refunded, return driver.ErrPaymentRefundedFully.
// If the balance is insufficient, return driver.ErrBalanceInsufficient.
// If it's not allowed to refund the payment, return driver.ErrUnallowed.
func (d *_WechatDriver) RefundPayment(ctx context.Context, req driver.CreateRefundRequest) (info driver.RefundInfo, err error) {
	svc := refundglobal.RefundsApiService{Client: d.client}
	resp, result, err := svc.Create(ctx, refundglobal.CreateRequest{
		Appid: &d.config.Appid,
		Mchid: &d.config.Mchid,

		TransactionId: nil,
		OutTradeNo:    &req.PaymentId,
		OutRefundNo:   &req.RefundId,
		NotifyUrl:     &req.CallbackUrl,
		Reason:        &req.RefundReason,
		Source:        nil, // REFUND_SOURCE_UNSETTLED_FUNDS, REFUND_SOURCE_RECHARGE_FUNDS

		Amount: &refundglobal.AmountReq{
			Refund:   &req.RefundAmount,  // 本次退款的总金额
			Total:    &req.PaymentAmount, // 原订单支付的总金额
			Currency: &req.PaymentCurrency,
		},
	})
	if result != nil && result.Response != nil {
		_ = result.Response.Body.Close()
	}
	if err != nil {
		if e, ok := err.(*core.APIError); ok {
			switch {
			case e.Code == "NOT_ENOUGH":
				err = driver.ErrBalanceInsufficient.WithMessage(e.Message)

			case e.Code == "RULE_LIMIT":
				err = driver.ErrUnallowed.WithReasonf("%s: %s", e.Code, e.Message)

			case e.Code == "INVALID_REQUEST" && strings.Contains(e.Message, "已全额退款"):
				err = driver.ErrPaymentRefundedFully

			default:
				err = fmt.Errorf("%s: %s", e.Code, e.Message)
			}
		}
		return
	}

	info = d.parseRefundRequest(resp)
	return
}

func (d *_WechatDriver) QueryRefund(ctx context.Context, req driver.QueryRefundRequest) (info driver.RefundInfo, ok bool, err error) {
	svc := refundglobal.RefundsApiService{Client: d.client}
	resp, result, err := svc.QueryByOutRefundNo(ctx, refundglobal.QueryByOutRefundNoRequest{
		OutRefundNo: &req.RefundId,
		Mchid:       &d.config.Mchid,
	})
	if result != nil && result.Response != nil {
		_ = result.Response.Body.Close()
	}

	switch e := err.(type) {
	case nil:
	case *core.APIError:
		if e.StatusCode == 404 {
			err = nil
		}
		return
	default:
		return
	}

	info = d.parseRefundRequest(resp)
	ok = true
	return
}

func (d *_WechatDriver) ParseCallbackRequest(ctx context.Context, req driver.CallbackRequest) (cbinfo driver.CallbackInfo, err error) {
	cbinfo.Type = req.Type
	switch req.Type {
	case driver.CallbackTypeRefund:
		var _req *notify.Request
		var _resp refundglobal.Refund
		_req, err = d.handler.ParseNotifyRequest(ctx, req.Request, &_resp)
		if err == nil {
			info := d.parseRefundRequest(&_resp)
			info.RefundReason = _req.Summary
			cbinfo.RefundInfo = &info
		}

	case driver.CallbackTypePayment:
		var trans payments.Transaction
		_, err = d.handler.ParseNotifyRequest(ctx, req.Request, &trans)
		if err == nil {
			info := d.parsePayRequest(&trans)
			cbinfo.PaymentInfo = &info
		}
	}
	return
}

// If err is nil, the response will be sent successfully.
// If err is not nil, the response will be sent with the error.
func (d *_WechatDriver) SendCallbackResponse(ctx context.Context, rw http.ResponseWriter, err error) {
	if err != nil {
		data := map[string]string{"code": "FAIL", "message": err.Error()}
		rw.(interface{ JSON(int, any) }).JSON(500, data)
	} else {
		rw.WriteHeader(200)
	}
}

/// ------------------------------------------------------------------------ ///

func (d *_WechatDriver) parsePayRequest(trans *payments.Transaction) (info driver.PaymentInfo) {
	if trans == nil || trans.TradeState == nil || *trans.TradeState != "SUCCESS" {
		info.TaskStatus = driver.TaskStatusUnknown
		return
	}

	info = driver.PaymentInfo{
		PaymentId: runtimex.Indirect(trans.OutTradeNo),

		ChannelPaymentId: runtimex.Indirect(trans.TransactionId),
		ChannelStatus:    runtimex.Indirect(trans.TradeState),
		ChannelData:      "",

		// PayerId:           "",
		// PayerPaidCurrency: "",
		// PayerPaidAmount:   0,
		// PayerPaidAt:       time.Time{},

		IsRefunded: false,
		TaskStatus: driver.TaskStatusSuccess,
	}

	if trans.Payer != nil {
		info.PayerId = runtimex.Indirect(trans.Payer.Openid)
	}
	if trans.Amount != nil {
		info.PayerPaidAmount = runtimex.Indirect(trans.Amount.PayerTotal)
		info.PayerPaidCurrency = runtimex.Indirect(trans.Amount.PayerCurrency)
	}
	if trans.SuccessTime != nil {
		info.PayerPaidAt, _ = time.Parse(time.RFC3339, *trans.SuccessTime)
	}

	var data ChannelData
	data.BankType = runtimex.Indirect(trans.BankType)
	if _len := len(trans.PromotionDetail); _len > 0 {
		data.Promotions = make([]Promotion, _len)
		for i := range trans.PromotionDetail {
			pd := &trans.PromotionDetail[i]
			data.Promotions[i] = Promotion{
				Name:     runtimex.Indirect(pd.Name),
				Type:     runtimex.Indirect(pd.Type),
				Scope:    runtimex.Indirect(pd.Scope),
				Currency: runtimex.Indirect(pd.Currency),
				Amount:   runtimex.Indirect(pd.Amount),

				WechatpayContribute: runtimex.Indirect(pd.WechatpayContributeAmount),
				MerchantContribute:  runtimex.Indirect(pd.MerchantContributeAmount),
				OtherContribute:     runtimex.Indirect(pd.OtherContributeAmount),
			}
		}
	}
	if data.BankType != "" || len(data.Promotions) > 0 {
		info.ChannelData = marshalChannelData(data, 24)
	}

	return
}

func (d *_WechatDriver) parseRefundRequest(r *refundglobal.Refund) (info driver.RefundInfo) {
	if r == nil {
		return
	}

	channelData := ChannelData{UserAccount: runtimex.Indirect(r.RecvAccount)}

	info = driver.RefundInfo{
		PaymentId: runtimex.Indirect(r.OutTradeNo),
		RefundId:  runtimex.Indirect(r.OutRefundNo),

		ChannelRefundId: r.GetRefundId(),
		ChannelStatus:   string(runtimex.Indirect(r.RefundStatus)),
		ChannelData:     marshalChannelData(channelData, 32),

		RefundedAt: runtimex.Indirect(r.SuccessTime),
	}
	if r.Amount != nil {
		info.RefundAmount = runtimex.Indirect(r.Amount.Refund)
		info.RefundCurrency = runtimex.Indirect(r.Amount.Currency)
	}

	// SUCCESS: 退款成功
	// CLOSED: 退款关闭
	// PROCESSING: 退款处理中
	// ABNORMAL: 退款异常，退款到银行发现用户的卡作废或者冻结了，导致原路退款银行卡失败，
	switch info.ChannelStatus {
	case "PROCESSING":
		info.TaskStatus = driver.TaskStatusProcessing

	case "SUCCESS":
		info.TaskStatus = driver.TaskStatusSuccess

	case "ABNORMAL":
		info.TaskStatus = driver.TaskStatusFailure

	case "CLOSED":
		info.TaskStatus = driver.TaskStatusClosed

	case "":
		if info.RefundedAt.IsZero() {
			info.TaskStatus = driver.TaskStatusUnknown
		} else {
			info.TaskStatus = driver.TaskStatusSuccess
		}

	default:
		info.TaskStatus = driver.TaskStatusUnknown
	}

	return
}
