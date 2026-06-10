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

package h5

import (
	"context"
	"fmt"
	"net/http"

	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/services"
	"github.com/xgfone/go-payment-driver-weixin/wechat/core/consts"
	"github.com/xgfone/go-payment-driver-weixin/wechat/services/internal/globalapi"
)

type H5ApiService services.Service

func (a *H5ApiService) Prepay(ctx context.Context, req PrepayRequest) (resp *PrepayResponse, result *core.APIResult, err error) {
	if err = globalapi.CheckMerchant(req.Mchid, req.SpMchid); err != nil {
		return nil, nil, err
	}
	if req.Description == nil {
		return nil, nil, fmt.Errorf("field `Description` is required and must be specified in PrepayRequest")
	}
	if req.OutTradeNo == nil {
		return nil, nil, fmt.Errorf("field `OutTradeNo` is required and must be specified in PrepayRequest")
	}
	if req.NotifyUrl == nil {
		return nil, nil, fmt.Errorf("field `NotifyUrl` is required and must be specified in PrepayRequest")
	}
	if req.Amount == nil {
		return nil, nil, fmt.Errorf("field `Amount` is required and must be specified in PrepayRequest")
	}
	if req.SceneInfo == nil {
		return nil, nil, fmt.Errorf("field `SceneInfo` is required and must be specified in PrepayRequest")
	}
	if req.MCCode == nil {
		return nil, nil, fmt.Errorf("field `MCCode` is required and must be specified in PrepayRequest")
	}

	req.TradeType = core.String("MWEB")
	requestPath := consts.WechatPayGlobalAPIServer + "/v3/global/transactions/mweb"
	result, err = a.Client.Request(ctx, http.MethodPost, requestPath, http.Header{}, nil, req, "application/json")
	if err != nil {
		return nil, result, err
	}

	resp = new(PrepayResponse)
	err = core.UnMarshalResponse(result.Response, resp)
	if err != nil {
		return nil, result, err
	}
	return resp, result, nil
}
