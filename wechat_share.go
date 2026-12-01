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
	"context"
	"errors"
	"net/http"

	"github.com/xgfone/go-payment-driver-weixin/wechat/core/consts"
	"github.com/xgfone/go-payment-driver/driver"
)

type _ShareMarkRequest struct {
	SubMchid   string `json:"sub_mchid,omitempty"`
	OutTradeNo string `json:"out_trade_no"`
	Currency   string `json:"currency"`
}

func (d *_WechatDriver) sharemark(ctx context.Context, preq driver.CreatePaymentRequest) (err error) {
	if !preq.Share {
		return
	}

	if preq.PaymentCurrency != "CNY" {
		return errors.New("wechat: only support currency 'CNY' for share")
	}

	req := _ShareMarkRequest{OutTradeNo: preq.PaymentId, Currency: preq.PaymentCurrency}
	requestPath := consts.WechatPayGlobalAPIServer + "/v3/global/profit-sharing/transactions/mark"
	result, err := d.client.Request(ctx, http.MethodPost, requestPath, http.Header{}, nil, req, "application/json")
	if result != nil && result.Response != nil {
		defer result.Response.Body.Close() //nolint:errcheck
	}
	return
}
