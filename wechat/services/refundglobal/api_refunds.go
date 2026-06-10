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

package refundglobal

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

type RefundsApiService services.Service

func (a *RefundsApiService) Create(ctx context.Context, req CreateRequest) (resp *Refund, result *core.APIResult, err error) {
	if err = globalapi.CheckMerchant(req.Mchid, req.SpMchid); err != nil {
		return nil, nil, err
	}
	if req.TransactionId == nil && req.OutTradeNo == nil {
		return nil, nil, fmt.Errorf("field `TransactionId` or `OutTradeNo` is required and must be specified in CreateRequest")
	}
	if req.OutRefundNo == nil {
		return nil, nil, fmt.Errorf("field `OutRefundNo` is required and must be specified in CreateRequest")
	}
	if req.Amount == nil {
		return nil, nil, fmt.Errorf("field `Amount` is required and must be specified in CreateRequest")
	}

	localVarPath := consts.WechatPayGlobalAPIServer + "/v3/global/refunds"
	result, err = a.Client.Request(ctx, http.MethodPost, localVarPath, http.Header{}, nil, req, core.SelectHeaderContentType([]string{"application/json"}))
	if err != nil {
		return nil, result, err
	}

	resp = new(Refund)
	err = core.UnMarshalResponse(result.Response, resp)
	if err != nil {
		return nil, result, err
	}
	return resp, result, nil
}

func (a *RefundsApiService) QueryById(ctx context.Context, req QueryByIdRequest) (resp *Refund, result *core.APIResult, err error) {
	if req.RefundId == nil {
		return nil, nil, fmt.Errorf("field `RefundId` is required and must be specified in QueryByIdRequest")
	}
	if err = globalapi.CheckMerchant(req.Mchid, req.SpMchid); err != nil {
		return nil, nil, err
	}

	localVarPath := consts.WechatPayGlobalAPIServer + "/v3/global/refunds/id/{refund_id}"
	localVarPath = strings.Replace(localVarPath, "{refund_id}", url.PathEscape(core.ParameterToString(*req.RefundId, "")), 1)
	return a.query(ctx, localVarPath, globalapi.MerchantQuery(req.Mchid, req.SpMchid, req.SubMchid))
}

func (a *RefundsApiService) QueryByOutRefundNo(ctx context.Context, req QueryByOutRefundNoRequest) (resp *Refund, result *core.APIResult, err error) {
	if req.OutRefundNo == nil {
		return nil, nil, fmt.Errorf("field `OutRefundNo` is required and must be specified in QueryByOutRefundNoRequest")
	}
	if err = globalapi.CheckMerchant(req.Mchid, req.SpMchid); err != nil {
		return nil, nil, err
	}

	localVarPath := consts.WechatPayGlobalAPIServer + "/v3/global/refunds/out-refund-no/{out_refund_no}"
	localVarPath = strings.Replace(localVarPath, "{out_refund_no}", url.PathEscape(core.ParameterToString(*req.OutRefundNo, "")), 1)
	return a.query(ctx, localVarPath, globalapi.MerchantQuery(req.Mchid, req.SpMchid, req.SubMchid))
}

func (a *RefundsApiService) query(ctx context.Context, path string, query url.Values) (resp *Refund, result *core.APIResult, err error) {
	result, err = a.Client.Request(ctx, http.MethodGet, path, http.Header{}, query, nil, core.SelectHeaderContentType(nil))
	if err != nil {
		return nil, result, err
	}

	resp = new(Refund)
	err = core.UnMarshalResponse(result.Response, resp)
	if err != nil {
		return nil, result, err
	}
	return resp, result, nil
}
