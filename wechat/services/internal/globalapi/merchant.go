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

package globalapi

import (
	"fmt"
	"net/url"

	"github.com/wechatpay-apiv3/wechatpay-go/core"
)

func CheckMerchant(mchid, spMchid *string) error {
	if mchid == nil && spMchid == nil {
		return fmt.Errorf("field `Mchid` or `SpMchid` is required")
	}
	return nil
}

func MerchantQuery(mchid, spMchid, subMchid *string) url.Values {
	query := url.Values{}
	if mchid != nil {
		query.Add("mchid", core.ParameterToString(*mchid, ""))
	}
	if spMchid != nil {
		query.Add("sp_mchid", core.ParameterToString(*spMchid, ""))
	}
	if subMchid != nil {
		query.Add("sub_mchid", core.ParameterToString(*subMchid, ""))
	}
	return query
}
