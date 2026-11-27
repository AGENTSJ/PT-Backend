package food

import (
	"context"
	"strings"

	. "pt/features/food/models"
)

// FoodService holds the food business logic. It works only with Food values;
// how they are stored (tables, transactions) is the repository's job.
type FoodService struct {
	foodRepo *FoodRepository
}

func NewFoodService(foodRepo *FoodRepository) *FoodService {
	return &FoodService{foodRepo: foodRepo}
}

func (s *FoodService) Create(ctx context.Context, req CreateFoodRequest) (*Food, error) {
	f := &Food{
		Name:     strings.TrimSpace(req.Name),
		ImageURL: req.ImageURL,
		Servings: make([]FoodServing, 0, len(req.Servings)),
	}
	for _, sr := range req.Servings {
		f.Servings = append(f.Servings, FoodServing{
			ServingsName: strings.TrimSpace(sr.ServingsName),
			Quantity:     sr.Quantity,
		})
	}

	if err := s.foodRepo.Create(ctx, f); err != nil {
		return nil, err
	}
	return f, nil
}

// GetByID returns a NotFound AppError if the food doesn't exist.
func (s *FoodService) GetByID(ctx context.Context, id int64) (*Food, error) {
	return s.foodRepo.GetByID(ctx, id)
}

func (s *FoodService) List(ctx context.Context) ([]Food, error) {
	return s.foodRepo.List(ctx)
}
