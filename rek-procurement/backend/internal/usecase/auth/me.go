package auth

import (
	"context"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"
)


func (s *AuthService) Me(ctx context.Context, userID int64) (*domain.User, error) {
	u, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		if errs.IsCode(err, errs.CodeRecordNotFound) {
			return nil, errs.New(errs.CodeUnauthorized, "user not found")
		}
		return nil, err
	}
	u.PasswordHash = ""
	return u, nil
}
