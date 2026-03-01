package orders

import (
	"time"

	"github.com/AbramovArseniy/ShopOrders/internal/dal/orders"
	"github.com/jackc/pgx/v5/pgtype"
)

func MapGetOrdersRboToDbParam(rbo GetUserOrdersRbo) orders.ListOrdersParams {
	orderTimeFrom := pgtype.Timestamp{}
	orderTimeTo := pgtype.Timestamp{}
	if rbo.OrderDateFilter.From != nil {
		from := *rbo.OrderDateFilter.From
		orderTimeFrom.Time = time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
		orderTimeFrom.Valid = true
	}
	if rbo.OrderDateFilter.To != nil {
		to := *rbo.OrderDateFilter.To
		orderTimeFrom.Time = time.Date(to.Year(), to.Month(), to.Day(), 23, 59, 59, 1e9-1, time.UTC)
		orderTimeTo.Valid = true
	}
	return orders.ListOrdersParams{
		StatusIds:     rbo.StatusIds,
		OrderDateFrom: orderTimeFrom,
		OrderDateTo:   orderTimeTo,
	}
}

func MapListOrdersDbToDto(rows []orders.ListOrdersRow) GetUserOrdersDto {
	orders := make([]Order, len(rows))
	for i, row := range rows {
		orders[i] = Order{
			Id:        row.OrderID,
			OrderDate: row.OrderDate.Time,
			Status: OrderStatus{
				Id:          row.StatusID,
				DisplayName: row.StatusName,
			},
			TotalPrice: row.TotalPrice,
		}
	}
	return GetUserOrdersDto{
		Orders: orders,
	}
}

func MapGetOrderDbToDto(order orders.GetOrderRow, items []orders.GetOrderItemsRow) GetOrderDto {
	orderItems := make([]OrderItemDto, len(items))
	total := 0.0
	for i, item := range items {
		orderItems[i] = OrderItemDto{
			ProductId:   item.ProductID,
			ProductName: item.ProductName,
			Quantity:    item.Quantity,
			UnitPrice:   item.ProductPrice,
			Unit:        item.ProductUnit,
			TotalPrice:  item.ProductPrice * item.Quantity,
		}
		total += item.ProductPrice * item.Quantity
	}
	return GetOrderDto{
		Order: Order{
			Id:        order.OrderID,
			OrderDate: order.OrderDate.Time,
			Status: OrderStatus{
				Id:          order.StatusID,
				DisplayName: order.StatusName,
			},
			TotalPrice: total,
		},
		Items: orderItems,
	}
}
