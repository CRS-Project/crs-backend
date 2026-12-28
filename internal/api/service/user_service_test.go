package service

import (
	"context"
	"testing"

	"github.com/CRS-Project/crs-backend/internal/dto"
	"github.com/CRS-Project/crs-backend/internal/entity"
	"github.com/CRS-Project/crs-backend/internal/pkg/meta"
	"github.com/CRS-Project/crs-backend/internal/utils"
	"github.com/google/uuid"
)

func stringPointer(value string) *string {
	return &value
}

func newUserServiceForUpdateTest(users ...entity.User) (*userService, *fakeUserRepository) {
	repo := newFakeUserRepository(users...)
	return &userService{
		userRepository:           repo,
		userDisciplineRepository: &fakeUserDisciplineRepository{},
	}, repo
}

func updateUserRequest(target entity.User, newPassword *string, oldPassword *string) dto.UpdateUserRequest {
	return dto.UpdateUserRequest{
		ID:               target.ID.String(),
		Name:             target.Name,
		Email:            target.Email,
		Password:         newPassword,
		OldPassword:      oldPassword,
		Initial:          target.Initial,
		Institution:      target.Institution,
		DisciplineNumber: target.DisciplineNumber,
	}
}

func assertPasswordUpdated(t *testing.T, repo *fakeUserRepository, userID uuid.UUID, expectedOld, expectedNew string) {
	t.Helper()

	updated := repo.byID[userID.String()]
	matchedNew, err := utils.CheckPassword(updated.Password, []byte(expectedNew))
	if err != nil || !matchedNew {
		t.Fatalf("expected new password to verify, matched=%v err=%v", matchedNew, err)
	}
	matchedOld, _ := utils.CheckPassword(updated.Password, []byte(expectedOld))
	if matchedOld {
		t.Fatal("expected old password to no longer verify")
	}
}

func TestRegularUserPasswordUpdateRequiresOldPassword(t *testing.T) {
	user := entity.User{
		ID:               uuid.New(),
		Name:             "Regular User",
		Email:            "regular@example.com",
		Password:         mustHashPassword(t, "OldPass123!"),
		Role:             entity.RoleContractor,
		Initial:          "RU",
		Institution:      "Institution",
		DisciplineNumber: 1,
		UserDisciplineID: uuid.New(),
	}
	service, repo := newUserServiceForUpdateTest(user)

	if _, err := service.Update(context.Background(), user.ID.String(), updateUserRequest(user, stringPointer("NewPass123!"), nil)); err == nil {
		t.Fatal("expected self password update without old_password to be rejected")
	}
	if repo.updateCount != 0 {
		t.Fatalf("expected no update when old_password missing, got %d", repo.updateCount)
	}

	if _, err := service.Update(context.Background(), user.ID.String(), updateUserRequest(user, stringPointer("NewPass123!"), stringPointer("WrongPass123!"))); err == nil {
		t.Fatal("expected self password update with wrong old_password to be rejected")
	}
	if repo.updateCount != 0 {
		t.Fatalf("expected no update when old_password wrong, got %d", repo.updateCount)
	}

	if _, err := service.Update(context.Background(), user.ID.String(), updateUserRequest(user, stringPointer("NewPass123!"), stringPointer("OldPass123!"))); err != nil {
		t.Fatalf("expected self password update with correct old_password to succeed: %v", err)
	}
	if repo.updateCount != 1 {
		t.Fatalf("expected one update, got %d", repo.updateCount)
	}
	assertPasswordUpdated(t, repo, user.ID, "OldPass123!", "NewPass123!")
}

func TestProfileUpdateWithEmptyPasswordFieldDoesNotRequireOldPassword(t *testing.T) {
	user := entity.User{
		ID:               uuid.New(),
		Name:             "Regular User",
		Email:            "regular@example.com",
		Password:         mustHashPassword(t, "OldPass123!"),
		Role:             entity.RoleContractor,
		Initial:          "RU",
		Institution:      "Institution",
		DisciplineNumber: 1,
		UserDisciplineID: uuid.New(),
	}
	service, repo := newUserServiceForUpdateTest(user)

	req := updateUserRequest(user, stringPointer(""), nil)
	req.Name = "Updated Name"
	if _, err := service.Update(context.Background(), user.ID.String(), req); err != nil {
		t.Fatalf("expected profile update with an empty password field to succeed without old_password, got error: %v", err)
	}
	if repo.updateCount != 1 {
		t.Fatalf("expected one update, got %d", repo.updateCount)
	}

	updated := repo.byID[user.ID.String()]
	if updated.Name != "Updated Name" {
		t.Fatalf("expected name to be updated, got %q", updated.Name)
	}
	matchedOld, err := utils.CheckPassword(updated.Password, []byte("OldPass123!"))
	if err != nil || !matchedOld {
		t.Fatal("expected password to remain unchanged when the password field is an empty string")
	}
}

func TestGetAllScopesUsersToOwnPackageExceptForSuperAdmin(t *testing.T) {
	pkgAID := uuid.New()
	pkgBID := uuid.New()

	discipline := &entity.UserDiscipline{ID: uuid.New(), Name: "Test Discipline"}

	contractorA := entity.User{ID: uuid.New(), Name: "Contractor A", Role: entity.RoleContractor, PackageID: &pkgAID, UserDiscipline: discipline}
	reviewerA := entity.User{ID: uuid.New(), Name: "Reviewer A", Role: entity.RoleReviewer, PackageID: &pkgAID, UserDiscipline: discipline}
	contractorB := entity.User{ID: uuid.New(), Name: "Contractor B", Role: entity.RoleContractor, PackageID: &pkgBID, UserDiscipline: discipline}
	superAdmin := entity.User{ID: uuid.New(), Name: "Super Admin", Role: entity.RoleSuperAdmin, PackageID: nil, UserDiscipline: discipline}

	service, _ := newUserServiceForUpdateTest(contractorA, reviewerA, contractorB, superAdmin)

	t.Run("a package user only sees users from their own package", func(t *testing.T) {
		users, _, err := service.GetAll(context.Background(), contractorA.ID.String(), meta.Meta{})
		if err != nil {
			t.Fatalf("expected GetAll to succeed, got error: %v", err)
		}
		if len(users) != 2 {
			t.Fatalf("expected 2 users from package A, got %d", len(users))
		}
		for _, u := range users {
			if u.ID == contractorB.ID.String() {
				t.Fatal("expected a user from another package to not be visible")
			}
		}
	})

	t.Run("super admin sees users from every package", func(t *testing.T) {
		users, _, err := service.GetAll(context.Background(), superAdmin.ID.String(), meta.Meta{})
		if err != nil {
			t.Fatalf("expected GetAll to succeed, got error: %v", err)
		}
		if len(users) != 4 {
			t.Fatalf("expected all 4 users to be visible to super admin, got %d", len(users))
		}
	})
}

func TestSuperAdminPasswordUpdateRules(t *testing.T) {
	admin := entity.User{
		ID:               uuid.New(),
		Name:             "Super Admin",
		Email:            "admin@example.com",
		Password:         mustHashPassword(t, "AdminOld123!"),
		Role:             entity.RoleSuperAdmin,
		Initial:          "SA",
		Institution:      "Institution",
		DisciplineNumber: 1,
		UserDisciplineID: uuid.New(),
	}
	target := entity.User{
		ID:               uuid.New(),
		Name:             "Target User",
		Email:            "target@example.com",
		Password:         mustHashPassword(t, "TargetOld123!"),
		Role:             entity.RoleReviewer,
		Initial:          "TU",
		Institution:      "Institution",
		DisciplineNumber: 1,
		UserDisciplineID: uuid.New(),
	}

	t.Run("self requires old password", func(t *testing.T) {
		service, repo := newUserServiceForUpdateTest(admin, target)

		if _, err := service.Update(context.Background(), admin.ID.String(), updateUserRequest(admin, stringPointer("AdminNew123!"), nil)); err == nil {
			t.Fatal("expected super admin self password update without old_password to be rejected")
		}
		if repo.updateCount != 0 {
			t.Fatalf("expected no update when old_password missing, got %d", repo.updateCount)
		}

		if _, err := service.Update(context.Background(), admin.ID.String(), updateUserRequest(admin, stringPointer("AdminNew123!"), stringPointer("AdminOld123!"))); err != nil {
			t.Fatalf("expected super admin self update with correct old_password to succeed: %v", err)
		}
		if repo.updateCount != 1 {
			t.Fatalf("expected one update, got %d", repo.updateCount)
		}
		assertPasswordUpdated(t, repo, admin.ID, "AdminOld123!", "AdminNew123!")
	})

	t.Run("other user does not require old password", func(t *testing.T) {
		service, repo := newUserServiceForUpdateTest(admin, target)

		if _, err := service.Update(context.Background(), admin.ID.String(), updateUserRequest(target, stringPointer("TargetNew123!"), nil)); err != nil {
			t.Fatalf("expected super admin to update other user's password without old_password: %v", err)
		}
		if repo.updateCount != 1 {
			t.Fatalf("expected one update, got %d", repo.updateCount)
		}
		assertPasswordUpdated(t, repo, target.ID, "TargetOld123!", "TargetNew123!")
	})
}

func mustHashPassword(t *testing.T, password string) string {
	t.Helper()

	hash, err := utils.HashPassword(password)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}
	return hash
}
