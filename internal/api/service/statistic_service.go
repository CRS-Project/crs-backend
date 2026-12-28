package service

import (
	"context"
	"net/http"

	"github.com/CRS-Project/crs-backend/internal/api/repository"
	"github.com/CRS-Project/crs-backend/internal/dto"
	myerror "github.com/CRS-Project/crs-backend/internal/pkg/error"
	"github.com/CRS-Project/crs-backend/internal/pkg/meta"
	"gorm.io/gorm"
)

type (
	StatisticService interface {
		GetAOCAndCommentChart(ctx context.Context, userId, packageId string) ([]dto.StatisticAOCAndCommentChart, error)
		GetCommentCard(ctx context.Context, userId, packageId string) (dto.StatisticAOCAndCommentCard, error)
		GetCommentUserChart(ctx context.Context, userId, packageId string) ([]dto.StatisticCommentUsersChart, error)
		GetCommentUserData(ctx context.Context, userId, packageId string, metaReq meta.Meta) ([]dto.StatisticCommentUsersData, meta.Meta, error)
	}

	statisticService struct {
		statisticRepository              repository.StatisticRepository
		commentRepository                repository.CommentRepository
		documentRepository               repository.DocumentRepository
		disciplineListDocumentRepository repository.DisciplineListDocumentRepository
		userRepository                   repository.UserRepository
		db                               *gorm.DB
	}
)

func NewStatistic(statisticRepository repository.StatisticRepository,
	commentRepository repository.CommentRepository,
	documentRepository repository.DocumentRepository,
	disciplineListDocumentRepository repository.DisciplineListDocumentRepository,
	userRepository repository.UserRepository,
	db *gorm.DB) StatisticService {
	return &statisticService{
		statisticRepository:              statisticRepository,
		commentRepository:                commentRepository,
		documentRepository:               documentRepository,
		disciplineListDocumentRepository: disciplineListDocumentRepository,
		userRepository:                   userRepository,
		db:                               db,
	}
}

// checkPackageAccess rejects users whose own package differs from the
// requested package id. A nil PackageID (SUPER ADMIN) has access to all
// packages.
func (s *statisticService) checkPackageAccess(ctx context.Context, userId, packageId string) error {
	user, err := s.userRepository.GetById(ctx, nil, userId)
	if err != nil {
		return err
	}

	if user.PackageID != nil && user.PackageID.String() != packageId {
		return myerror.New("you don't have permission for this package", http.StatusUnauthorized)
	}

	return nil
}

func (s *statisticService) GetAOCAndCommentChart(ctx context.Context, userId, packageId string) ([]dto.StatisticAOCAndCommentChart, error) {
	if err := s.checkPackageAccess(ctx, userId, packageId); err != nil {
		return nil, err
	}
	return s.statisticRepository.GetAOCAndCommentChart(ctx, nil, packageId)
}

func (s *statisticService) GetCommentCard(ctx context.Context, userId, packageId string) (dto.StatisticAOCAndCommentCard, error) {
	if err := s.checkPackageAccess(ctx, userId, packageId); err != nil {
		return dto.StatisticAOCAndCommentCard{}, err
	}
	return s.statisticRepository.GetCommentCard(ctx, nil, packageId)
}

func (s *statisticService) GetCommentUserChart(ctx context.Context, userId, packageId string) ([]dto.StatisticCommentUsersChart, error) {
	if err := s.checkPackageAccess(ctx, userId, packageId); err != nil {
		return nil, err
	}
	return s.statisticRepository.GetCommentUserChart(ctx, nil, packageId)
}

func (s *statisticService) GetCommentUserData(ctx context.Context, userId, packageId string, metaReq meta.Meta) ([]dto.StatisticCommentUsersData, meta.Meta, error) {
	if err := s.checkPackageAccess(ctx, userId, packageId); err != nil {
		return nil, meta.Meta{}, err
	}
	return s.statisticRepository.GetCommentUserData(ctx, nil, packageId, metaReq)
}
