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

// Package refundglobal implements WeChat Pay Global refund APIs.
package refundglobal

import (
	"time"

	"github.com/xgfone/go-payment-driver-weixin/wechat/services/payments"
)

type AmountReq struct {
	Refund   *int64         `json:"refund,omitempty"`
	Total    *int64         `json:"total,omitempty"`
	Currency *string        `json:"currency,omitempty"`
	From     []FundFromItem `json:"from,omitempty"`
}

type FundFromItem struct {
	FundSource *string `json:"fund_source,omitempty"`
	Amount     *int64  `json:"amount,omitempty"`
}

type CreateRequest struct {
	Appid         *string    `json:"appid,omitempty"`
	Mchid         *string    `json:"mchid,omitempty"`
	SpAppid       *string    `json:"sp_appid,omitempty"`
	SpMchid       *string    `json:"sp_mchid,omitempty"`
	SubAppid      *string    `json:"sub_appid,omitempty"`
	SubMchid      *string    `json:"sub_mchid,omitempty"`
	TransactionId *string    `json:"transaction_id,omitempty"`
	OutTradeNo    *string    `json:"out_trade_no,omitempty"`
	OutRefundNo   *string    `json:"out_refund_no,omitempty"`
	Reason        *string    `json:"reason,omitempty"`
	Source        *string    `json:"source,omitempty"`
	NotifyUrl     *string    `json:"notify_url,omitempty"`
	Amount        *AmountReq `json:"amount,omitempty"`
}

type QueryByIdRequest struct {
	RefundId *string `json:"refund_id,omitempty"`
	Mchid    *string `json:"mchid,omitempty"`
	SpMchid  *string `json:"sp_mchid,omitempty"`
	SubMchid *string `json:"sub_mchid,omitempty"`
}

type QueryByOutRefundNoRequest struct {
	OutRefundNo *string `json:"out_refund_no,omitempty"`
	Mchid       *string `json:"mchid,omitempty"`
	SpMchid     *string `json:"sp_mchid,omitempty"`
	SubMchid    *string `json:"sub_mchid,omitempty"`
}

type Refund struct {
	Id            *string    `json:"id,omitempty"`
	Mchid         *string    `json:"mchid,omitempty"`
	SpMchid       *string    `json:"sp_mchid,omitempty"`
	SubMchid      *string    `json:"sub_mchid,omitempty"`
	RefundId      *string    `json:"refund_id,omitempty"` // If empty, use Id instead.
	TransactionId *string    `json:"transaction_id,omitempty"`
	OutTradeNo    *string    `json:"out_trade_no,omitempty"`
	OutRefundNo   *string    `json:"out_refund_no,omitempty"`
	Channel       *string    `json:"channel,omitempty"`
	RecvAccount   *string    `json:"recv_account,omitempty"`
	SuccessTime   *time.Time `json:"success_time,omitempty"`
	CreateTime    *time.Time `json:"create_time,omitempty"`
	Status        *string    `json:"status,omitempty"`
	RefundStatus  *string    `json:"refund_status,omitempty"`
	FundSource    *string    `json:"fund_source,omitempty"`
	Amount        *Amount    `json:"amount,omitempty"`
}

func (r *Refund) GetRefundId() string {
	if r.RefundId != nil && *r.RefundId != "" {
		return *r.RefundId
	}
	return *r.Id
}

type Amount struct {
	Currency           *string        `json:"currency,omitempty"`
	Refund             *int64         `json:"refund,omitempty"`
	PayerRefund        *int64         `json:"payer_refund,omitempty"`
	PayerCurrency      *string        `json:"payer_currency,omitempty"`
	SettlementRefund   *int64         `json:"settlement_refund,omitempty"`
	SettlementCurrency *string        `json:"settlement_currency,omitempty"`
	ExchangeRate       *ExchangeRate  `json:"exchange_rate,omitempty"`
	From               []FundFromItem `json:"from,omitempty"`
}

type ExchangeRate = payments.ExchangeRate
