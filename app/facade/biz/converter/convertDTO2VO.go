package converter

import (
	"fmt"
	"strings"

	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
)

func convertAddress2String(a *order.Address) string {
	if a == nil {
		return ""
	}
	parts := []string{a.Province, a.City, a.District, a.Street}
	sb := strings.Builder{}
	for _, p := range parts {
		if p == "" {
			continue
		}
		if sb.Len() > 0 {
			sb.WriteString("-")
		}
		sb.WriteString(p)
	}
	if a.ZipCode != 0 {
		sb.WriteString(fmt.Sprintf(": zip:%d", a.ZipCode))
	}
	return sb.String()
}
