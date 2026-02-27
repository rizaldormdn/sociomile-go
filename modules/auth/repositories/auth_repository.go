package repositories

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sociomile/modules/auth/dto"
	userModel "sociomile/modules/auth/models"

	"gorm.io/gorm"
)

type AuthRepository struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) FindByEmail(ctx context.Context, email string) (*userModel.User, error) {
	var user userModel.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *AuthRepository) FindAgent(ctx context.Context, tenantID uint) ([]dto.UserAgentData, error) {
	var agents []dto.UserAgentData
	result := r.db.WithContext(ctx).Raw(`
    	SELECT 
			id, 
			username, 
			email, 
			role, 
			status
    	FROM users
    	WHERE tenant_id = ? AND role = ?`,
		tenantID, "agent",
	).Scan(&agents)
	log.Printf("RowsAffected: %d, Error: %v, Agents: %+v", result.RowsAffected, result.Error, agents)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to find agents: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	log.Printf("AuthRepository FindAgent: tenantID=%d, agents found=%d", tenantID, len(agents))

	return agents, nil
}

func (r *AuthRepository) FindUserByID(ctx context.Context, userID uint) (*userModel.User, error) {
	var user userModel.User
	err := r.db.WithContext(ctx).Where("id = ?", userID).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *AuthRepository) FindRefreshToken(ctx context.Context, token string) (*userModel.RefreshToken, error) {
	var refreshToken userModel.RefreshToken
	err := r.db.WithContext(ctx).Where("token = ?", token).First(&refreshToken).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &refreshToken, nil
}

func (r *AuthRepository) Create(ctx context.Context, user *userModel.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *AuthRepository) CreateRefreshToken(ctx context.Context, refreshToken *userModel.RefreshToken) error {
	return r.db.WithContext(ctx).Create(refreshToken).Error
}

func (r *AuthRepository) DeleteRefreshToken(ctx context.Context, token string) error {
	return r.db.WithContext(ctx).Where("token = ?", token).Delete(&userModel.RefreshToken{}).Error
}

func (r *AuthRepository) DeleteAllRefreshToken(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&userModel.RefreshToken{}).Error
}
