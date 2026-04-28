package repositories

import (
	"context"
	"errors"

	"gin-web-push/app/Models"
	"gin-web-push/app/Support/pagination"

	"gorm.io/gorm"
)

// AppRepository defines the data access contract for App entities.
type AppRepository interface {
	FindByID(ctx context.Context, id uint) (*models.App, error)
	FindByIDAndOwner(ctx context.Context, id, userID uint) (*models.App, error)
	FindByUserID(ctx context.Context, userID uint) ([]models.App, error)
	Create(ctx context.Context, app *models.App) error
	Update(ctx context.Context, app *models.App, updates map[string]interface{}) error
	Delete(ctx context.Context, id uint) error
	Paginate(ctx context.Context, userID uint, page, pageSize int) ([]models.App, int64, error)
}

type appRepository struct {
	db *gorm.DB
}

// NewAppRepository creates a GORM-backed AppRepository.
func NewAppRepository(db *gorm.DB) AppRepository {
	return &appRepository{db: db}
}

func (r *appRepository) FindByID(ctx context.Context, id uint) (*models.App, error) {
	var app models.App
	if err := r.db.WithContext(ctx).First(&app, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &app, nil
}

func (r *appRepository) FindByIDAndOwner(ctx context.Context, id, userID uint) (*models.App, error) {
	var app models.App
	if err := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		First(&app).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &app, nil
}

func (r *appRepository) FindByUserID(ctx context.Context, userID uint) ([]models.App, error) {
	var apps []models.App
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&apps).Error; err != nil {
		return nil, err
	}
	return apps, nil
}

func (r *appRepository) Create(ctx context.Context, app *models.App) error {
	return r.db.WithContext(ctx).Create(app).Error
}

func (r *appRepository) Update(ctx context.Context, app *models.App, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(app).Updates(updates).Error
}

func (r *appRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.App{}, id).Error
}

func (r *appRepository) Paginate(ctx context.Context, userID uint, page, pageSize int) ([]models.App, int64, error) {
	var apps []models.App
	var total int64

	offset := pagination.Offset(page, pageSize)
	q := r.db.WithContext(ctx).Model(&models.App{}).Where("user_id = ?", userID)

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Offset(offset).Limit(pageSize).Find(&apps).Error; err != nil {
		return nil, 0, err
	}
	return apps, total, nil
}
