package products

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/AbramovArseniy/ShopOrders/internal/app/utils"
	"github.com/AbramovArseniy/ShopOrders/internal/dal/products"
	"github.com/gorilla/mux"
)

type Handler struct {
	productsDb      products.DBTX
	productsQuerier products.Querier
}

func New(db products.DBTX) *Handler {
	return &Handler{
		productsDb:      db,
		productsQuerier: products.New(),
	}
}

func (h *Handler) ListProducts(r *http.Request, req ListProductsRbo) (ListProductsDto, error) {
	ctx := r.Context()
	res, err := h.productsQuerier.ListProducts(ctx, h.productsDb, req.CategoryIds)
	if err != nil {
		return ListProductsDto{}, fmt.Errorf("list products: %w", err)
	}
	dto := MapListProductsDbToDto(res)
	return dto, nil
}

func (h *Handler) ListCategories(r *http.Request, _ any) (ListCategoriesDto, error) {
	ctx := r.Context()
	res, err := h.productsQuerier.ListCategories(ctx, h.productsDb)
	if err != nil {
		return ListCategoriesDto{}, fmt.Errorf("list categories: %w", err)
	}
	return MapListCategoriesDbToDto(res), nil
}

func (h *Handler) AddCategory(r *http.Request, req AddCategoryRbo) (AddCategoryDto, error) {
	ctx := r.Context()
	id, err := h.productsQuerier.AddCategory(ctx, h.productsDb, req.Name)
	if err != nil {
		return AddCategoryDto{}, fmt.Errorf("add category: %w", err)
	}
	return AddCategoryDto{Id: id}, nil
}

func (h *Handler) AddProduct(r *http.Request, req AddProductRbo) (AddProductDto, error) {
	ctx := r.Context()
	dbParams := products.AddProductParams{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		UnitID:      req.UnitID,
	}
	id, err := h.productsQuerier.AddProduct(ctx, h.productsDb, dbParams)
	if err != nil {
		return AddProductDto{}, fmt.Errorf("add product: %w", err)
	}
	for _, categoryId := range req.CategoryIds {
		err = h.productsQuerier.AddProductCategory(ctx, h.productsDb, products.AddProductCategoryParams{
			ProductID:  int32(id),
			CategoryID: categoryId,
		})
		if err != nil {
			return AddProductDto{}, fmt.Errorf("add product category: %w", err)
		}
	}
	return AddProductDto{Id: id}, nil
}

func (h *Handler) GetProduct(r *http.Request, _ any) (Product, error) {
	ctx := r.Context()
	productId := r.URL.Query().Get("productId")
	if productId == "" {
		return Product{}, fmt.Errorf("%w: missing product id", utils.ErrorBadRequest)
	}
	id, err := strconv.ParseInt(productId, 10, 32)
	if err != nil {
		return Product{}, fmt.Errorf("%w: invalid product id: %w", utils.ErrorBadRequest, err)
	}
	res, err := h.productsQuerier.GetProduct(ctx, h.productsDb, id)
	if err != nil {
		return Product{}, fmt.Errorf("get product: %w", err)
	}

	resp := Product{
		Id:          res.ID,
		Name:        res.Name,
		Description: "",
		Price:       res.Price,
		Unit:        res.UnitName,
	}
	if res.Description != nil {
		resp.Description = *res.Description
	}

	return resp, nil
}

func (h *Handler) UpdateProduct(r *http.Request, req UpdateProductRbo) (any, error) {
	ctx := r.Context()
	requestedId := mux.Vars(r)["productId"]
	if requestedId == "" {
		return nil, fmt.Errorf("%w: missing product id", utils.ErrorBadRequest)
	}
	productId, err := strconv.ParseInt(requestedId, 10, 32)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid product id: %w", utils.ErrorBadRequest, err)
	}

	dbParams := products.UpdateProductParams{
		ID:          productId,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		UnitID:      req.UnitID,
	}
	err = h.productsQuerier.UpdateProduct(ctx, h.productsDb, dbParams)
	if err != nil {
		return nil, fmt.Errorf("update product: %w", err)
	}
	if len(req.CategoryIds) != 0 {
		err = h.productsQuerier.DeleteProductCategories(ctx, h.productsDb, int32(productId))
		if err != nil {
			return nil, fmt.Errorf("update product categories: %w", err)
		}

		for _, categoryId := range req.CategoryIds {
			err = h.productsQuerier.AddProductCategory(ctx, h.productsDb, products.AddProductCategoryParams{
				ProductID:  int32(productId),
				CategoryID: categoryId,
			})
			if err != nil {
				return nil, fmt.Errorf("update product categories: %w", err)
			}
		}
	}
	return nil, nil
}
