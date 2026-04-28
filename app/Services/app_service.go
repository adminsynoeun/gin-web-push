package services

import (
	"context"
	"fmt"
	"time"

	"gin-web-push/app/Models"
	"gin-web-push/app/Repositories"
	"gin-web-push/app/Providers/cache"
	"gin-web-push/app/Support/pagination"
)

const appCacheTTL = 5 * time.Minute

// AppService defines the business logic contract for App management.
type AppService interface {
	GetUserApps(ctx context.Context, userID uint) ([]models.App, error)
	GetAppByID(ctx context.Context, id, userID uint) (*models.App, error)
	PaginateApps(ctx context.Context, userID uint, page, pageSize int) ([]models.App, pagination.Meta, error)
}

type appService struct {
	appRepo repositories.AppRepository
	cache   *cache.Client
}

// NewAppService constructs an AppService with its dependencies.
func NewAppService(appRepo repositories.AppRepository, cache *cache.Client) AppService {
	return &appService{
		appRepo: appRepo,
		cache:   cache,
	}
}

// GetUserApps returns all apps for a user, with Redis caching.
func (s *appService) GetUserApps(ctx context.Context, userID uint) ([]models.App, error) {
	cacheKey := fmt.Sprintf("apps:user:%d", userID)

	var apps []models.App
	if err := s.cache.Get(ctx, cacheKey, &apps); err == nil {
		return apps, nil // cache hit
	}

	apps, err := s.appRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Populate cache asynchronously — never block the response on a cache write.
	go func() {
		bgCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = s.cache.Set(bgCtx, cacheKey, apps, appCacheTTL)
	}()

	return apps, nil
}

// GetAppByID returns a single app owned by userID.
func (s *appService) GetAppByID(ctx context.Context, id, userID uint) (*models.App, error) {
	cacheKey := fmt.Sprintf("apps:%d:user:%d", id, userID)

	var app models.App
	if err := s.cache.Get(ctx, cacheKey, &app); err == nil {
		return &app, nil
	}

	appPtr, err := s.appRepo.FindByIDAndOwner(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	go func() {
		bgCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = s.cache.Set(bgCtx, cacheKey, appPtr, appCacheTTL)
	}()

	return appPtr, nil
}

// PaginateApps returns a paginated list of apps for a user.
func (s *appService) PaginateApps(ctx context.Context, userID uint, page, pageSize int) ([]models.App, pagination.Meta, error) {
	page, pageSize = pagination.NormalizePage(page, pageSize)
	apps, total, err := s.appRepo.Paginate(ctx, userID, page, pageSize)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	return apps, pagination.NewMeta(page, pageSize, total), nil
}
