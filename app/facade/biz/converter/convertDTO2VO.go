package converter

import (
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
	"strings"
)

func convertAddress2String(a *order.Address) string {
	sb := strings.Builder{}
	sb.WriteString(a.Country + "-" + a.City + "-" + a.State + "-" + a.StreetAddress)
	sb.WriteString(": 邮政编码：" + string(a.ZipCode))
	return sb.String()
}
