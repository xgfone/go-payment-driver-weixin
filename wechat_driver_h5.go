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

	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/xgfone/go-payment-driver-weixin/wechat/services/payments/h5"
	"github.com/xgfone/go-payment-driver-weixin/wechat/services/payments/native"
	"github.com/xgfone/go-payment-driver/driver"
)

// https://pay.weixin.qq.com/doc/global/v3/zh/4013014399

func init() {
	registerWechatBuilder("h5", func(d _WechatDriver) (driver.Driver, error) {
		if err := d.checkConfig(); err != nil {
			return nil, err
		}
		if err := d.checkConfigStore(); err != nil {
			return nil, err
		}
		return &WechatNativeDriver{_WechatDriver: d}, nil
	})
}

type WechatH5Driver struct{ _WechatDriver }

func (d *WechatH5Driver) CreatePayment(ctx context.Context, req driver.CreatePaymentRequest) (info driver.PayLinkInfo, err error) {
	if err = d.CheckCreatePaymentRequest(&req); err != nil {
		return
	}

	if err = d.sharemark(ctx, req); err != nil {
		return
	}

	expiretime := req.GetExipredAt()
	svc := h5.H5ApiService{Client: d.client}
	resp, result, err := svc.Prepay(ctx, h5.PrepayRequest{
		Appid: core.String(d.config.Appid), // 公众号ID
		Mchid: core.String(d.config.Mchid), // 直连商户号

		Description: &req.PaymentDesc, // 商品描述
		OutTradeNo:  &req.PaymentId,   // 商户订单号
		TimeExpire:  &expiretime,      // 订单失效时间，格式为rfc3339格式
		NotifyUrl:   &req.CallbackUrl, // 必须为直接可访问的URL: 1. HTTPS；2. 不允许携带查询串

		Attach: nil, // 附加数据
		MCCode: &d.config.MCCode,
		Amount: &native.Amount{
			Total:    &req.PaymentAmount, // 订单总金额，单位为分
			Currency: &req.PaymentCurrency,
		},

		SceneInfo: &h5.SceneInfo{
			PayerClientIp: &req.Buyer.ClientIp,
			StoreInfo: &h5.StoreInfo{
				Name:    &d.config.StoreName,
				Address: &d.config.StoreAddr,
			},
		},
	})
	if result != nil && result.Response != nil {
		defer result.Response.Body.Close() //nolint:errcheck
	}

	if resp != nil {
		info.PayLink = *resp.MwebUrl
	}
	return
}
