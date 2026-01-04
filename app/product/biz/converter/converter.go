package converter

import (
	"encoding/json"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
)

func ConvertStrings2Categories(strs []string) ([]model.Category, error) {
	ans := make([]model.Category, 0)
	for s := range strs {
		cate := model.Category{}
		err := json.Unmarshal([]byte(strs[s]), &cate)
		if err != nil {
			return nil, err
		}
		ans = append(ans, cate)
	}
	return ans, nil
}
