package db

import (
	"errors"
	"log/slog"

	"gorm.io/gorm"

	"github.com/icon-manager/backend/internal/auth"
	"github.com/icon-manager/backend/internal/config"
	"github.com/icon-manager/backend/internal/model"
)

// SeedRBAC upserts the permission catalog and builtin roles. Idempotent:
// builtin permission sets are written only on first role creation so admin
// edits to editor/viewer survive restarts.
func SeedRBAC(gdb *gorm.DB) error {
	for _, p := range model.PermissionCatalog() {
		var existing model.AppPermission
		err := gdb.Where("code = ?", p.Code).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := gdb.Create(&p).Error; err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		if err := gdb.Model(&existing).Updates(map[string]any{
			"module": p.Module, "name": p.Name, "description": p.Description, "sort": p.Sort,
		}).Error; err != nil {
			return err
		}
	}

	for _, br := range model.BuiltinRoles() {
		var role model.AppRole
		err := gdb.Where("code = ?", br.Code).First(&role).Error
		if err == nil {
			if err := gdb.Model(&role).Updates(map[string]any{
				"name": br.Name, "description": br.Description, "is_builtin": 1,
			}).Error; err != nil {
				return err
			}
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		role = model.AppRole{Code: br.Code, Name: br.Name, Description: br.Description, IsBuiltin: 1}
		if err := gdb.Create(&role).Error; err != nil {
			return err
		}
		if br.Perms == nil {
			continue // admin bypasses; no rows needed
		}
		for _, code := range br.Perms {
			if err := gdb.Create(&model.AppRolePermission{RoleID: role.ID, PermCode: code}).Error; err != nil {
				return err
			}
		}
		slog.Info("seeded builtin role", "code", br.Code, "perms", len(br.Perms))
	}
	return nil
}

// SeedAdmin upserts the single admin user from env. Idempotent on restart.
func SeedAdmin(gdb *gorm.DB, cfg *config.Config) error {
	var existing model.AppUser
	err := gdb.Where("username = ?", cfg.AdminUsername).First(&existing).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	hash, err := auth.HashPassword(cfg.AdminPassword)
	if err != nil {
		return err
	}
	user := model.AppUser{
		Username:     cfg.AdminUsername,
		PasswordHash: hash,
		Role:         "admin",
		DisplayName:  "管理员",
	}
	if err := gdb.Create(&user).Error; err != nil {
		return err
	}
	slog.Info("seeded admin user", "username", cfg.AdminUsername)
	return nil
}