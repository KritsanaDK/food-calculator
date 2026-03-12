package models

type OrderRequest struct {
	Items    map[string]int `json:"items"`
	IsMember bool           `json:"is_member"`
}
