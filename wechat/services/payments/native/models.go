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

// Package native implements WeChat Pay Global Native payment APIs.
package native

import (
	"time"

	"github.com/xgfone/go-payment-driver-weixin/wechat/services/payments"
)

type Amount = payments.PrepayAmount
type Detail = payments.Detail
type GoodsDetail = payments.GoodsDetail
type Payer = payments.Payer
type SceneInfo = payments.SceneInfo
type StoreInfo = payments.StoreInfo

type PrepayRequest struct {
	Appid       *string `json:"appid,omitempty"`
	Mchid       *string `json:"mchid,omitempty"`
	SpAppid     *string `json:"sp_appid,omitempty"`
	SpMchid     *string `json:"sp_mchid,omitempty"`
	SubAppid    *string `json:"sub_appid,omitempty"`
	SubMchid    *string `json:"sub_mchid,omitempty"`
	Description *string `json:"description,omitempty"`
	OutTradeNo  *string `json:"out_trade_no,omitempty"`
	Attach      *string `json:"attach,omitempty"`
	NotifyUrl   *string `json:"notify_url,omitempty"`
	GoodsTag    *string `json:"goods_tag,omitempty"`

	LimitPay   []string   `json:"limit_pay,omitempty"`
	Amount     *Amount    `json:"amount,omitempty"`
	Detail     *Detail    `json:"detail,omitempty"`
	Payer      *Payer     `json:"payer,omitempty"`
	SceneInfo  *SceneInfo `json:"scene_info,omitempty"`
	TimeExpire *time.Time `json:"time_expire,omitempty"`

	MCCode    *string `json:"merchant_category_code,omitempty"`
	TradeType *string `json:"trade_type,omitempty"` // JSAPI, NATIVE, APP, MWEB, MICROPAY
}

type PrepayResponse struct {
	CodeUrl *string `json:"code_url,omitempty"`
}
