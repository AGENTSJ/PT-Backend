package advices

import (
	"context"
	"strings"

	. "pt/features/advices/models"
)

// AdvicesService holds the business logic for a user's coaching advices.
type AdvicesService struct {
	advicesRepo *AdvicesRepository
}

// AdvicesServiceInstance is the one AdvicesService the app uses; other features
// import it instead of building their own.
var AdvicesServiceInstance = &AdvicesService{advicesRepo: advicesRepository}

func (s *AdvicesService) CreateAdvice(ctx context.Context, userID int64, req CreateAdviceRequest) (*Advice, error) {
	a := &Advice{
		UserID:      userID,
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
		Conditions:  strings.TrimSpace(req.Conditions),
		Category:    req.Category,
		Status:      req.Status,
	}
	if err := s.advicesRepo.CreateAdvice(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

// ListAdvices returns all the user's advices, newest first. The app groups
// them by status.
func (s *AdvicesService) ListAdvices(ctx context.Context, userID int64) ([]*Advice, error) {
	return s.advicesRepo.ListAdvices(ctx, userID)
}

// UpdateAdviceStatus moves an advice to another status, e.g. from onGoing to
// worked.
func (s *AdvicesService) UpdateAdviceStatus(ctx context.Context, userID, id int64, req UpdateAdviceStatusRequest) (*Advice, error) {
	return s.advicesRepo.UpdateAdviceStatus(ctx, userID, id, req.Status)
}

func (s *AdvicesService) DeleteAdvice(ctx context.Context, userID, id int64) error {
	return s.advicesRepo.DeleteAdvice(ctx, userID, id)
}
