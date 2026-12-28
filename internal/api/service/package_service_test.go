package service

import (
	"context"
	"testing"

	"github.com/CRS-Project/crs-backend/internal/entity"
)

func TestPackageGeneratePDFRejectsCrossPackageAccess(t *testing.T) {
	pkgA := newTestPackage("Package A")
	pkgB := newTestPackage("Package B")

	contractorA := newTestUserForPackage(entity.RoleContractor, &pkgA.ID)
	superAdmin := newTestUserForPackage(entity.RoleSuperAdmin, nil)

	service := &packageService{
		packageRepository: newFakePackageRepository(pkgA, pkgB),
		userRepository:    newFakeUserRepository(contractorA, superAdmin),
	}

	t.Run("contractor from a different package is rejected", func(t *testing.T) {
		_, _, err := service.GeneratePDF(context.Background(), contractorA.ID.String(), pkgB.ID.String())
		assertUnauthorized(t, err)
	})

	t.Run("contractor for their own package is not rejected by the permission check", func(t *testing.T) {
		_, _, err := service.GeneratePDF(context.Background(), contractorA.ID.String(), pkgA.ID.String())
		// The permission check passes and execution reaches the next
		// repository call (GetContractorByPackage), which the fake does not
		// implement; this confirms checkPackageAccess did not reject it.
		if err == nil || err.Error() != "not implemented" {
			t.Fatalf("expected the permission check to pass for the user's own package, got: %v", err)
		}
	})
}

func TestPackageGenerateExcelRejectsCrossPackageAccess(t *testing.T) {
	pkgA := newTestPackage("Package A")
	pkgB := newTestPackage("Package B")

	contractorA := newTestUserForPackage(entity.RoleContractor, &pkgA.ID)

	service := &packageService{
		packageRepository: newFakePackageRepository(pkgA, pkgB),
		userRepository:    newFakeUserRepository(contractorA),
	}

	_, _, err := service.GenerateExcel(context.Background(), contractorA.ID.String(), pkgB.ID.String())
	assertUnauthorized(t, err)
}
