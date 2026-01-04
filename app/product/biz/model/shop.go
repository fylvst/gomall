package model

type Shop struct {
	Base
	Name string `json:"name"`
}

func (s Shop) TableName() string {
	return "shop"
}
