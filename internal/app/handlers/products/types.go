package products

type ListProductsRbo struct {
	CategoryIds []int32 `json:"categoryIds,omitempty"`
}

type ListProductsDto struct {
	Products []Product `json:"products"`
}

type Product struct {
	Id          int64   `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Unit        string  `json:"unit"`
}

type ListCategoriesDto struct {
	Categories []Category `json:"categories"`
}

type Category struct {
	Id          int64  `json:"id"`
	DisplayName string `json:"displayName"`
}

type AddCategoryRbo struct {
	Name string `json:"name"`
}

type AddCategoryDto struct {
	Id int64 `json:"id"`
}

type AddProductRbo struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Price       float64 `json:"price"`
	UnitID      int32   `json:"unitId"`
	CategoryIds []int32 `json:"categoryIds,omitempty"`
}

type AddProductDto struct {
	Id int64 `json:"id"`
}

type UpdateProductRbo struct {
	Name        *string  `json:"name,omitempty"`
	Description *string  `json:"description,omitempty"`
	Price       *float64 `json:"price,omitempty"`
	UnitID      *int32   `json:"unitId,omitempty"`
	CategoryIds []int32  `json:"categoryIds,omitempty"`
}
