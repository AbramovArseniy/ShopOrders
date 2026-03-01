package users

import (
	"github.com/AbramovArseniy/ShopOrders/internal/dal/users"
)

type Handler struct {
	usersDb      users.DBTX
	usersQuerier users.Querier
}

func New(db users.DBTX) *Handler {
	return &Handler{
		usersDb:      db,
		usersQuerier: users.New(),
	}
}
