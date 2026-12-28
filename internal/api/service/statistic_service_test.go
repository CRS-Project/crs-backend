package service

import (
	"context"
	"testing"

	"github.com/CRS-Project/crs-backend/internal/entity"
	"github.com/CRS-Project/crs-backend/internal/pkg/meta"
)

func TestStatisticEndpointsRejectCrossPackageAccess(t *testing.T) {
	pkgA := newTestPackage("Package A")
	pkgB := newTestPackage("Package B")

	contractorA := newTestUserForPackage(entity.RoleContractor, &pkgA.ID)
	superAdmin := newTestUserForPackage(entity.RoleSuperAdmin, nil)

	newService := func() (*statisticService, *fakeStatisticRepository) {
		statisticRepo := &fakeStatisticRepository{}
		return &statisticService{
			statisticRepository: statisticRepo,
			userRepository:      newFakeUserRepository(contractorA, superAdmin),
		}, statisticRepo
	}

	t.Run("GetAOCAndCommentChart rejects a user from a different package", func(t *testing.T) {
		service, _ := newService()
		_, err := service.GetAOCAndCommentChart(context.Background(), contractorA.ID.String(), pkgB.ID.String())
		assertUnauthorized(t, err)
	})

	t.Run("GetAOCAndCommentChart allows access to the user's own package", func(t *testing.T) {
		service, repo := newService()
		_, err := service.GetAOCAndCommentChart(context.Background(), contractorA.ID.String(), pkgA.ID.String())
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if repo.lastPackageID != pkgA.ID.String() {
			t.Fatalf("expected repository to be called with package A, got: %s", repo.lastPackageID)
		}
	})

	t.Run("GetCommentCard rejects a user from a different package", func(t *testing.T) {
		service, _ := newService()
		_, err := service.GetCommentCard(context.Background(), contractorA.ID.String(), pkgB.ID.String())
		assertUnauthorized(t, err)
	})

	t.Run("GetCommentUserChart rejects a user from a different package", func(t *testing.T) {
		service, _ := newService()
		_, err := service.GetCommentUserChart(context.Background(), contractorA.ID.String(), pkgB.ID.String())
		assertUnauthorized(t, err)
	})

	t.Run("GetCommentUserData rejects a user from a different package", func(t *testing.T) {
		service, _ := newService()
		_, _, err := service.GetCommentUserData(context.Background(), contractorA.ID.String(), pkgB.ID.String(), meta.Meta{})
		assertUnauthorized(t, err)
	})

	t.Run("super admin can access any package", func(t *testing.T) {
		service, repo := newService()
		_, err := service.GetAOCAndCommentChart(context.Background(), superAdmin.ID.String(), pkgB.ID.String())
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if repo.lastPackageID != pkgB.ID.String() {
			t.Fatalf("expected repository to be called with package B, got: %s", repo.lastPackageID)
		}
	})
}
