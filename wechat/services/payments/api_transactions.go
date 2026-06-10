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

package payments

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/services"
	"github.com/xgfone/go-payment-driver-weixin/wechat/core/consts"
	"github.com/xgfone/go-payment-driver-weixin/wechat/services/internal/globalapi"
)

type TransactionsApiService services.Service

func (a *TransactionsApiService) CloseOrder(ctx context.Context, req CloseOrderRequest) (result *core.APIResult, err error) {
	var requestPath string
	switch {
	case req.TransactionId != nil:
		requestPath = fmt.Sprintf("%s/v3/global/transactions/id/%s/close",
			consts.WechatPayGlobalAPIServer, url.PathEscape(*req.TransactionId))

	case req.OutTradeNo != nil:
		requestPath = fmt.Sprintf("%s/v3/global/transactions/out-trade-no/%s/close",
			consts.WechatPayGlobalAPIServer, url.PathEscape(*req.OutTradeNo))

	default:
		return nil, fmt.Errorf("field `TransactionId` or `OutTradeNo` is required and must be specified in CloseOrderRequest")
	}

	if err = globalapi.CheckMerchant(req.Mchid, req.SpMchid); err != nil {
		return nil, err
	}

	postBody := &CloseRequest{Mchid: req.Mchid, SpMchid: req.SpMchid, SubMchid: req.SubMchid}
	return a.Client.Request(ctx, http.MethodPost, requestPath, http.Header{}, nil, postBody, "application/json")
}

func (a *TransactionsApiService) QueryOrderById(ctx context.Context, req QueryOrderByIdRequest) (resp *Transaction, result *core.APIResult, err error) {
	if req.TransactionId == nil {
		return nil, nil, fmt.Errorf("field `TransactionId` is required and must be specified in QueryOrderByIdRequest")
	}
	if err = globalapi.CheckMerchant(req.Mchid, req.SpMchid); err != nil {
		return nil, nil, err
	}

	requestPath := consts.WechatPayGlobalAPIServer + "/v3/global/transactions/id/{id}"
	requestPath = strings.Replace(requestPath, "{id}", url.PathEscape(core.ParameterToString(*req.TransactionId, "")), 1)
	query := globalapi.MerchantQuery(req.Mchid, req.SpMchid, req.SubMchid)

	return a.query(ctx, requestPath, query)
}

func (a *TransactionsApiService) QueryOrderByOutTradeNo(ctx context.Context, req QueryOrderByOutTradeNoRequest) (resp *Transaction, result *core.APIResult, err error) {
	if req.OutTradeNo == nil {
		return nil, nil, fmt.Errorf("field `OutTradeNo` is required and must be specified in QueryOrderByOutTradeNoRequest")
	}
	if err = globalapi.CheckMerchant(req.Mchid, req.SpMchid); err != nil {
		return nil, nil, err
	}

	requestPath := consts.WechatPayGlobalAPIServer + "/v3/global/transactions/out-trade-no/{out_trade_no}"
	requestPath = strings.Replace(requestPath, "{out_trade_no}", url.PathEscape(core.ParameterToString(*req.OutTradeNo, "")), 1)
	query := globalapi.MerchantQuery(req.Mchid, req.SpMchid, req.SubMchid)

	return a.query(ctx, requestPath, query)
}

func (a *TransactionsApiService) query(ctx context.Context, path string, query url.Values) (resp *Transaction, result *core.APIResult, err error) {
	result, err = a.Client.Request(ctx, http.MethodGet, path, http.Header{}, query, nil, core.SelectHeaderContentType(nil))
	if err != nil {
		return nil, result, err
	}

	resp = new(Transaction)
	err = core.UnMarshalResponse(result.Response, resp)
	if err != nil {
		return nil, result, err
	}
	return resp, result, nil
}
