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

// Package payments contains shared models for WeChat Pay Global payments.
package payments

type PrepayAmount struct {
	Total    *int64  `json:"total,omitempty"`
	Currency *string `json:"currency,omitempty"`
}

type CloseOrderRequest struct {
	TransactionId *string `json:"transaction_id,omitempty"`
	OutTradeNo    *string `json:"out_trade_no,omitempty"`
	Mchid         *string `json:"mchid,omitempty"`
	SpMchid       *string `json:"sp_mchid,omitempty"`
	SubMchid      *string `json:"sub_mchid,omitempty"`
}

type CloseRequest struct {
	Mchid    *string `json:"mchid,omitempty"`
	SpMchid  *string `json:"sp_mchid,omitempty"`
	SubMchid *string `json:"sub_mchid,omitempty"`
}

type Detail struct {
	CostPrice   *int64        `json:"cost_price,omitempty"`
	ReceiptId   *string       `json:"receipt_id,omitempty"`
	GoodsDetail []GoodsDetail `json:"goods_detail,omitempty"`
}

type GoodsDetail struct {
	GoodsId      *string `json:"goods_id,omitempty"`
	WxpayGoodsId *string `json:"wxpay_goods_id,omitempty"`
	GoodsName    *string `json:"goods_name,omitempty"`
	Category     *string `json:"category,omitempty"`
	Quantity     *int64  `json:"quantity,omitempty"`
	Price        *int64  `json:"price,omitempty"`
}

type QueryOrderByIdRequest struct {
	TransactionId *string `json:"transaction_id,omitempty"`

	Mchid    *string `json:"mchid,omitempty"`
	SpMchid  *string `json:"sp_mchid,omitempty"`
	SubMchid *string `json:"sub_mchid,omitempty"`
}

type QueryOrderByOutTradeNoRequest struct {
	OutTradeNo *string `json:"out_trade_no,omitempty"`

	Mchid    *string `json:"mchid,omitempty"`
	SpMchid  *string `json:"sp_mchid,omitempty"`
	SubMchid *string `json:"sub_mchid,omitempty"`
}

type SceneInfo struct {
	PayerClientIp *string    `json:"payer_client_ip,omitempty"`
	OperatorId    *string    `json:"operator_id,omitempty"`
	DeviceId      *string    `json:"device_id,omitempty"`
	DeviceIp      *string    `json:"device_ip,omitempty"`
	StoreInfo     *StoreInfo `json:"store_info,omitempty"`
}

type StoreInfo struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	Address *string `json:"address,omitempty"`
}

// Transaction is the decrypted payment transaction resource returned by
// WeChat Pay Global query APIs and payment result notifications.
type Transaction struct {
	Appid *string `json:"appid,omitempty"`
	Mchid *string `json:"mchid,omitempty"`

	SpAppid  *string `json:"sp_appid,omitempty"`
	SpMchid  *string `json:"sp_mchid,omitempty"`
	SubAppid *string `json:"sub_appid,omitempty"`
	SubMchid *string `json:"sub_mchid,omitempty"`

	OutTradeNo    *string `json:"out_trade_no,omitempty"`
	TransactionId *string `json:"id,omitempty"`

	TradeType      *string `json:"trade_type,omitempty"`
	TradeState     *string `json:"trade_state,omitempty"`
	TradeStateDesc *string `json:"trade_state_desc,omitempty"`

	BankType        *string           `json:"bank_type,omitempty"`
	Attach          *string           `json:"attach,omitempty"`
	SuccessTime     *string           `json:"success_time,omitempty"`
	Payer           *Payer            `json:"payer,omitempty"`
	Amount          *Amount           `json:"amount,omitempty"`
	PromotionDetail []PromotionDetail `json:"promotion_detail,omitempty"`
}

type Payer struct {
	Openid    *string `json:"openid,omitempty"`
	SpOpenid  *string `json:"sp_openid,omitempty"`
	SubOpenid *string `json:"sub_openid,omitempty"`
}

type Amount struct {
	Total         *int64        `json:"total,omitempty"`
	Currency      *string       `json:"currency,omitempty"`
	PayerTotal    *int64        `json:"payer_total,omitempty"`
	PayerCurrency *string       `json:"payer_currency,omitempty"`
	ExchangeRate  *ExchangeRate `json:"exchange_rate,omitempty"`
}

type ExchangeRate struct {
	Type *string `json:"type,omitempty"`
	Rate *int64  `json:"rate,omitempty"`
}

type PromotionDetail struct {
	PromotionId *string `json:"promotion_id,omitempty"`
	ActivityId  *string `json:"activity_id,omitempty"`
	Name        *string `json:"name,omitempty"`
	Scope       *string `json:"scope,omitempty"`
	Type        *string `json:"type,omitempty"`
	Amount      *int64  `json:"amount,omitempty"`
	Currency    *string `json:"currency,omitempty"`

	WechatpayContributeAmount *int64 `json:"wechatpay_contribute_amount,omitempty"`
	MerchantContributeAmount  *int64 `json:"merchant_contribute_amount,omitempty"`
	OtherContributeAmount     *int64 `json:"other_contribute_amount,omitempty"`

	GoodsDetail []PromotionGoodsDetail `json:"goods_detail,omitempty"`
}

type PromotionGoodsDetail struct {
	GoodsId        *string `json:"goods_id,omitempty"`
	GoodsRemark    *string `json:"goods_remark,omitempty"`
	DiscountAmount *int64  `json:"discount_amount,omitempty"`
	Quantity       *int64  `json:"quantity,omitempty"`
	Price          *int64  `json:"price,omitempty"`
}
