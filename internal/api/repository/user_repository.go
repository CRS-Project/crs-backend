package repository

import (
	"context"

	"github.com/CRS-Project/crs-backend/internal/entity"
	"github.com/CRS-Project/crs-backend/internal/pkg/meta"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type (
	UserRepository interface {
		Create(ctx context.Context, tx *gorm.DB, user entity.User, preloads ...string) (entity.User, error)
		GetAll(ctx context.Context, tx *gorm.DB, packageId string, metaReq meta.Meta, preloads ...string) ([]entity.User, meta.Meta, error)
		GetById(ctx context.Context, tx *gorm.DB, userId string, preloads ...string) (entity.User, error)
		GetByEmail(ctx context.Context, tx *gorm.DB, email string, preloads ...string) (entity.User, error)
		GetContractorByPackage(ctx context.Context, tx *gorm.DB, packageId string, preloads ...string) (entity.User, error)
		Update(ctx context.Context, tx *gorm.DB, user entity.User, preloads ...string) (entity.User, error)
		Delete(ctx context.Context, tx *gorm.DB, user entity.User) error
	}

	userRepository struct {
		db *gorm.DB
	}
)

func NewUser(db *gorm.DB) UserRepository {
	return &userRepository{db}
}

func (r *userRepository) Create(ctx context.Context, tx *gorm.DB, user entity.User, preloads ...string) (entity.User, error) {
	if tx == nil {
		tx = r.db
	}

	for _, preload := range preloads {
		tx = tx.Preload(preload)
	}

	if err := tx.WithContext(ctx).Create(&user).Error; err != nil {
		return user, err
	}

	return user, nil
}

func (r *userRepository) GetAll(ctx context.Context, tx *gorm.DB, packageId string, metaReq meta.Meta, preloads ...string) ([]entity.User, meta.Meta, error) {
	if tx == nil {
		tx = r.db
	}

	for _, preload := range preloads {
		tx = tx.Preload(preload)
	}

	var users []entity.User

	tx = tx.WithContext(ctx).Model(entity.User{}).
		Joins("LEFT JOIN packages ON packages.id = users.package_id").
		Joins("LEFT JOIN user_disciplines ON user_disciplines.id = users.user_discipline_id")

	if packageId != "" {
		tx = tx.Where("users.package_id = ?", packageId)
	}

	filterMap := metaReq.SeparateFilter()
	if find, ok := filterMap["search"]; ok {
		tx = tx.Where("users.name ILIKE ? OR users.email ILIKE ? OR users.initial ILIKE ? OR users.role ILIKE ? OR packages.name ILIKE ? OR user_disciplines.name ILIKE ?",
			"%"+find+"%",
			"%"+find+"%",
			"%"+find+"%",
			"%"+find+"%",
			"%"+find+"%",
			"%"+find+"%")
	}

	if err := WithFilters(tx, &metaReq,
		AddModels(entity.User{}),
		AddCustomField("search", "")).Find(&users).Error; err != nil {
		return nil, metaReq, err
	}

	return users, metaReq, nil
}

func (r *userRepository) GetById(ctx context.Context, tx *gorm.DB, userId string, preloads ...string) (entity.User, error) {
	if tx == nil {
		tx = r.db
	}

	for _, preload := range preloads {
		tx = tx.Preload(preload)
	}

	var user entity.User
	if err := tx.WithContext(ctx).Take(&user, "id = ?", userId).Error; err != nil {
		return entity.User{}, err
	}

	return user, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, tx *gorm.DB, email string, preloads ...string) (entity.User, error) {
	if tx == nil {
		tx = r.db
	}

	for _, preload := range preloads {
		tx = tx.Preload(preload)
	}

	var user entity.User
	if err := tx.WithContext(ctx).Take(&user, "email = ?", email).Error; err != nil {
		return entity.User{}, err
	}

	return user, nil
}

func (r *userRepository) GetContractorByPackage(ctx context.Context, tx *gorm.DB, packageId string, preloads ...string) (entity.User, error) {
	if tx == nil {
		tx = r.db
	}

	for _, preload := range preloads {
		tx = tx.Preload(preload)
	}

	var contractor entity.User
	if err := tx.WithContext(ctx).Take(&contractor, "package_id = ? AND role = 'CONTRACTOR'", packageId).Error; err != nil {
		return entity.User{}, err
	}

	return contractor, nil
}

func (r *userRepository) Update(ctx context.Context, tx *gorm.DB, user entity.User, preloads ...string) (entity.User, error) {
	if tx == nil {
		tx = r.db
	}

	for _, preload := range preloads {
		tx = tx.Preload(preload)
	}

	if err := tx.WithContext(ctx).Save(&user).Error; err != nil {
		return entity.User{}, err
	}

	return user, nil
}

func (r *userRepository) Delete(ctx context.Context, tx *gorm.DB, user entity.User) error {
	if tx == nil {
		tx = r.db
	}

	// persist deleted_by if provided
	if user.DeletedBy != uuid.Nil {
		if err := tx.WithContext(ctx).Model(&entity.User{}).
			Where("id = ?", user.ID).
			Updates(map[string]interface{}{"deleted_by": user.DeletedBy}).Error; err != nil {
			return err
		}
	}

	if err := tx.WithContext(ctx).Delete(&user).Error; err != nil {
		return err
	}

	return nil
}
