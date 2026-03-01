package users

import "time"

type GetUserOrdersRbo struct {
	StatusIds       []int32    `json:"statusIds,omitempty"`
	OrderDateFilter TimeFilter `json:"orderDateFilter,omitempty"`
}

type GetUserOrdersDto struct {
	Orders []Order `json:"orders"`
}

type TimeFilter struct {
	From *time.Time `json:"from,omitempty"`
	To   *time.Time `json:"to,omitempty"`
}

type Order struct {
	Id        int64       `json:"id"`
	OrderDate time.Time   `json:"orderDate"`
	Status    OrderStatus `json:"status"`
}

type OrderStatus struct {
	Id          int32  `json:"id"`
	DisplayName string `json:"displayName"`
}
