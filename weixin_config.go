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
	"errors"
	"fmt"
)

const Type = "weixin"

// https://pay.weixin.qq.com/doc/v3/merchant/4013070756

type Config struct {
	Mchid string `validate:"required"` // The merchant id
	Appid string `validate:"required"` // The weixin appid

	MerchantApikey string `json:",omitempty"` // The APIv3 key of the merchant
	MerchantPrikey string `json:",omitempty"` // The PEM private key of the merchant certificate
	MerchantCertsn string `json:",omitempty"` // The serial number of the merchant certificate

	// New: Optional
	WeixinPubKeyId string `json:",omitempty"` // The ID of the PEM public key of weixin
	WeixinPubKey   string `json:",omitempty"` // The PEM public key of weixin

	/// For Weixin H5
	H5Type string `json:",omitempty"` // Wap, iOS, Android

	/// For Wechat
	MCCode    string `json:",omitempty"` // The merchant category code is required for wechat
	StoreName string `json:",omitempty"` // The name of the merchant store for wechat H5
	StoreAddr string `json:",omitempty"` // The address of the merchant store for wechat H5

	////// Deprecated //////
	Apikey string `json:",omitempty"` // Use MerchantApikey instead
	Prikey string `json:",omitempty"` // Use MerchantPrikey instead
	Certsn string `json:",omitempty"` // Use MerchantCertsn instead

	PubKey   string `json:",omitempty"` // Use WeixinPubKey instead
	PubKeyId string `json:",omitempty"` // Use WeixinPubKeyId instead
}

func (c *Config) Init() error {
	return c.init()
}

func (c *Config) init() (err error) {
	switch c.H5Type {
	case "Wap", "iOS", "Android":
	case "":
	default:
		return fmt.Errorf("invalid H5Type: %s", c.H5Type)
	}

	trySetEmptyField(&c.MerchantApikey, c.Apikey)
	trySetEmptyField(&c.MerchantPrikey, c.Prikey)
	trySetEmptyField(&c.MerchantCertsn, c.Certsn)
	trySetEmptyField(&c.WeixinPubKeyId, c.PubKeyId)
	trySetEmptyField(&c.WeixinPubKey, c.PubKey)

	if c.MerchantApikey == "" {
		return errors.New("missing MerchantApikey")
	}
	if c.MerchantPrikey == "" {
		return errors.New("missing MerchantPrikey")
	}
	if c.MerchantCertsn == "" {
		return errors.New("missing MerchantCertsn")
	}

	return
}

func (c *Config) Desensitize() {
	*c = Config{
		Mchid:  c.Mchid,
		Appid:  c.Appid,
		H5Type: c.H5Type,
		MCCode: c.MCCode,
	}
}

func trySetEmptyField(dst *string, src string) {
	if src != "" && *dst == "" {
		*dst = src
	}
}

/// ------------------------------------------------------------------------ ///

type (
	Promotion struct {
		Name     string `json:",omitempty"`
		Type     string `json:",omitempty"`
		Scope    string `json:",omitempty"`
		StockId  string `json:",omitempty"`
		CouponId string `json:",omitempty"`
		Currency string `json:",omitempty"`
		Amount   int64  `json:",omitempty"`

		WechatpayContribute int64 `json:",omitempty"`
		MerchantContribute  int64 `json:",omitempty"`
		OtherContribute     int64 `json:",omitempty"`
	}

	ChannelData struct {
		// For Pay
		BankType   string      `json:",omitempty"`
		Promotions []Promotion `json:",omitzero"`

		// For Refund
		UserAccount string `json:",omitempty"`
	}
)
