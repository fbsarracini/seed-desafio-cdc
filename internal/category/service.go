package category

import "context"

type CategoryService struct {
	repository *CategoryRepository
}

func NewCategoryService(repository *CategoryRepository) *CategoryService {
	return &CategoryService{repository: repository}
}

func (c *CategoryService) Create(context context.Context, req CreateRequest) {

}
