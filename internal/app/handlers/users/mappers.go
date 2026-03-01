package users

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

func MapOrderDbToDto(rows []orders.ListOrdersRow) GetUserOrdersDto {
	orders := make([]Order, len(rows))
	for i, row := range rows {
		orders[i] = Order{
			Id:        row.OrderID,
			OrderDate: row.OrderDate.Time,
			Status: OrderStatus{
				Id:          row.StatusID,
				DisplayName: row.StatusName,
			},
		}
	}
	return GetUserOrdersDto{
		Orders: orders,
	}
}
