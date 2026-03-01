package orders

import "time"

type GetUserOrdersRbo struct {
	StatusIds       []int32    `json:"statusIds,omitempty"`
	OrderDateFilter TimeFilter `json:"orderDateFilter,omitempty"`
}

type GetUserOrdersDto struct {
	Orders []Order `json:"orders"`
}

type GetOrderDto struct {
	Order
	Items []OrderItemDto `json:"items"`
}

type OrderItemDto struct {
	ProductId   int32   `json:"productId"`
	ProductName string  `json:"productName"`
	Quantity    float64 `json:"quantity"`
	UnitPrice   float64 `json:"unitPrice"`
	Unit        string  `json:"unit"`
	TotalPrice  float64 `json:"totalPrice"`
}

type CreateOrderRbo struct {
	PlannedCompletionDate time.Time      `json:"plannedCompletionDate,omitempty"`
	Items                 []OrderItemRbo `json:"items"`
}

type OrderItemRbo struct {
	ProductId int32   `json:"productId"`
	Quantity  float64 `json:"quantity"`
}

type TimeFilter struct {
	From *time.Time `json:"from,omitempty"`
	To   *time.Time `json:"to,omitempty"`
}

type Order struct {
	Id         int64       `json:"id"`
	OrderDate  time.Time   `json:"orderDate"`
	Status     OrderStatus `json:"status"`
	TotalPrice float64     `json:"totalPrice"`
}

type OrderStatus struct {
	Id          int32  `json:"id"`
	DisplayName string `json:"displayName"`
}
