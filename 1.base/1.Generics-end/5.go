package order

import (
	"encoding/json"
	"time"
)
type Order struct{
	ID int `json:"id"`
	Amount  float64   `json:"amount"`
    Remark  string    `json:"remark,omitempty"`
    Created time.Time `json:"created_at"`
}
func MarshalOrder(o Order) ([]byte, error){
	return  json.Marshal(o)
}
func UnmarshalOrder(data []byte) (Order, error){
	var o Order
	error := json.Unmarshal(data, &o)
	return o, error
}