package products

import "github.com/AbramovArseniy/ShopOrders/internal/dal/products"

func MapListProductsDbToDto(rows []products.ListProductsRow) ListProductsDto {
	products := make([]Product, len(rows))
	for i, row := range rows {
		products[i] = Product{
			Id:    row.ID,
			Name:  row.Name,
			Price: row.Price,
			Unit:  row.UnitName,
		}
		if row.Description != nil {
			products[i].Description = *row.Description
		}
	}
	return ListProductsDto{
		Products: products,
	}
}

func MapListCategoriesDbToDto(rows []products.Category) ListCategoriesDto {
	categories := make([]Category, len(rows))
	for i, row := range rows {
		categories[i] = Category{
			Id:          row.ID,
			DisplayName: row.Name,
		}
	}
	return ListCategoriesDto{
		Categories: categories,
	}
}
