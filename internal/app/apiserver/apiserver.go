package apiserver

import (
	"net/http"

	"github.com/AbramovArseniy/ShopOrders/internal/app/handlers/orders"
	"github.com/AbramovArseniy/ShopOrders/internal/app/handlers/products"
	"github.com/AbramovArseniy/ShopOrders/internal/app/handlers/users"
	"github.com/AbramovArseniy/ShopOrders/internal/app/utils"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
)

type APIServer struct {
	orders     *orders.Handler
	products   *products.Handler
	users      *users.Handler
	serverAddr string
	router     *mux.Router
}

func NewServer(serverAddr string, db *pgx.Conn) *APIServer {
	return &APIServer{
		orders:     orders.New(db),
		products:   products.New(db),
		users:      users.New(db),
		serverAddr: serverAddr,
		router:     mux.NewRouter(),
	}
}

func (s *APIServer) Start() error {
	s.configureRouter()
	return http.ListenAndServe(s.serverAddr, s.router)
}

func (s *APIServer) configureRouter() {
	s.router.HandleFunc("/orders/list", s.handleOrdersList())
	s.router.HandleFunc("/orders/get/{orderId}", s.handleOrdersGetOne())
	s.router.HandleFunc("/orders/create", s.handleOrdersCreate())
	s.router.HandleFunc("/products/list", s.handleProductsList())
	s.router.HandleFunc("/products/add", s.handleProductsAdd())
	s.router.HandleFunc("/products/get/{productId}", s.handleProductsGetOne())
	s.router.HandleFunc("/products/update/{productId}", s.handleProductsUpdate())
	s.router.HandleFunc("/categories/add", s.handleCategoriesAdd())
	s.router.HandleFunc("/categories/list", s.handleCategoriesList())
}

func (s *APIServer) handleOrdersList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			handler := utils.Wrap(s.orders.GetUserOrders)
			handler(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *APIServer) handleOrdersGetOne() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handler := utils.Wrap(s.orders.GetOrder)
			handler(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *APIServer) handleOrdersCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			handler := utils.Wrap(s.orders.CreateOrder)
			handler(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *APIServer) handleProductsList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			handler := utils.Wrap(s.products.ListProducts)
			handler(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *APIServer) handleProductsAdd() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			handler := utils.Wrap(s.products.AddProduct)
			handler(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *APIServer) handleProductsGetOne() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handler := utils.Wrap(s.products.GetProduct)
			handler(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *APIServer) handleProductsUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			handler := utils.Wrap(s.products.UpdateProduct)
			handler(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *APIServer) handleCategoriesAdd() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			handler := utils.Wrap(s.products.AddCategory)
			handler(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *APIServer) handleCategoriesList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handler := utils.Wrap(s.products.ListCategories)
			handler(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *APIServer) handleNotImplemented() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
		w.Write([]byte("Not implemented"))
	}
}
