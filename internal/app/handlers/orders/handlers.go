package orders

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/AbramovArseniy/ShopOrders/internal/app/utils"
	"github.com/AbramovArseniy/ShopOrders/internal/dal/orders"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgtype"
)

type Handler struct {
	ordersDb      orders.DBTX
	ordersQuerier orders.Querier
}

func New(db orders.DBTX) *Handler {
	return &Handler{
		ordersDb:      db,
		ordersQuerier: orders.New(),
	}
}

func (h *Handler) GetUserOrders(r *http.Request, req GetUserOrdersRbo) (GetUserOrdersDto, error) {
	ctx := r.Context()
	userId, ok := ctx.Value(utils.UserIdContextKey).(int64)
	if !ok {
		return GetUserOrdersDto{}, fmt.Errorf("error parsing current userId")
	}
	dbParams := MapGetOrdersRboToDbParam(req)
	dbParams.UserID = userId
	res, err := h.ordersQuerier.ListOrders(ctx, h.ordersDb, dbParams)
	if err != nil {
		return GetUserOrdersDto{}, fmt.Errorf("list orders: %w", err)
	}
	dto := MapListOrdersDbToDto(res)
	return dto, nil
}

func (h *Handler) GetOrder(r *http.Request, req any) (GetOrderDto, error) {
	ctx := r.Context()
	userId, ok := ctx.Value(utils.UserIdContextKey).(int64)
	if !ok {
		return GetOrderDto{}, fmt.Errorf("error parsing current userId")
	}
	orderIdStr, ok := mux.Vars(r)["orderId"]
	if !ok {
		return GetOrderDto{}, fmt.Errorf("error parsing orderId from path")
	}
	orderId, err := strconv.ParseInt(orderIdStr, 10, 64)
	if err != nil {
		return GetOrderDto{}, fmt.Errorf("error parsing orderId from path: %w", err)
	}
	dbParams := orders.GetOrderParams{
		ID:     orderId,
		UserID: userId,
	}
	order, err := h.ordersQuerier.GetOrder(ctx, h.ordersDb, dbParams)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GetOrderDto{}, utils.ErrorNotFound
		}
		return GetOrderDto{}, fmt.Errorf("get order: %w", err)
	}

	items, err := h.ordersQuerier.GetOrderItems(ctx, h.ordersDb, orderId)
	if err != nil {
		return GetOrderDto{}, fmt.Errorf("get order items: %w", err)
	}
	dto := MapGetOrderDbToDto(order, items)
	return dto, nil
}

func (h *Handler) CreateOrder(r *http.Request, req CreateOrderRbo) (any, error) {
	ctx := r.Context()
	userId, ok := ctx.Value(utils.UserIdContextKey).(int64)
	if !ok {
		return nil, fmt.Errorf("error parsing current userId")
	}
	dbParams := orders.CreateOrderParams{
		UserID: userId,
		PlannedCompletionDate: pgtype.Timestamp{
			Time:  req.PlannedCompletionDate,
			Valid: !req.PlannedCompletionDate.IsZero(),
		},
	}
	orderId, err := h.ordersQuerier.CreateOrder(ctx, h.ordersDb, dbParams)
	if err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	for _, item := range req.Items {
		_, err = h.ordersQuerier.CreateOrderItem(ctx, h.ordersDb, orders.CreateOrderItemParams{
			OrderID:   orderId,
			ProductID: item.ProductId,
			Quantity:  item.Quantity,
		})
		if err != nil {
			return nil, fmt.Errorf("create order item: %w", err)
		}
	}
	return nil, nil
}
