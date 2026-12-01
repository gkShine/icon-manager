package service

import (
	"errors"

	"gorm.io/gorm"

	"github.com/icon-manager/backend/internal/authz"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/model"
	"github.com/icon-manager/backend/internal/validation"
)

type RoleService struct {
	DB       *gorm.DB
	Resolver *authz.Resolver
}

func NewRoleService(db *gorm.DB, r *authz.Resolver) *RoleService {
	return &RoleService{DB: db, Resolver: r}
}

type RoleView struct {
	model.AppRole
	Permissions []string `json:"permissions"`
	UserCount   int64    `json:"user_count"`
}

func (s *RoleService) view(r model.AppRole) RoleView {
	v := RoleView{AppRole: r, Permissions: []string{}}
	if r.Code == "admin" {
		for _, p := range model.PermissionCatalog() {
			v.Permissions = append(v.Permissions, p.Code)
		}
	} else {
		var rps []model.AppRolePermission
		s.DB.Where("role_id = ?", r.ID).Order("perm_code ASC").Find(&rps)
		for _, rp := range rps {
			v.Permissions = append(v.Permissions, rp.PermCode)
		}
	}
	s.DB.Model(&model.AppUser{}).Where("role = ?", r.Code).Count(&v.UserCount)
	return v
}

func (s *RoleService) List() ([]RoleView, *httpx.AppError) {
	var roles []model.AppRole
	if err := s.DB.Order("id ASC").Find(&roles).Error; err != nil {
		return nil, httpx.ErrInternal("查询角色失败")
	}
	views := make([]RoleView, 0, len(roles))
	for _, r := range roles {
		views = append(views, s.view(r))
	}
	return views, nil
}

func (s *RoleService) Get(id uint64) (*RoleView, *httpx.AppError) {
	var r model.AppRole
	if err := s.DB.First(&r, id).Error; err != nil {
		return nil, httpx.ErrNotFound("角色不存在")
	}
	v := s.view(r)
	return &v, nil
}

func validatePermCodes(codes []string) ([]string, *httpx.AppError) {
	catalog := map[string]bool{}
	for _, p := range model.PermissionCatalog() {
		catalog[p.Code] = true
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(codes))
	for _, c := range codes {
		if !catalog[c] {
			return nil, httpx.ErrValidation("未知权限点: " + c)
		}
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out, nil
}

type RoleInput struct {
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

func (s *RoleService) Create(in RoleInput) (*RoleView, *httpx.AppError) {
	if !validation.RoleCodeValid(in.Code) {
		return nil, httpx.ErrValidation("角色代码必须为 2-64 位小写字母、数字、下划线或连字符，且以字母开头")
	}
	if in.Code == "admin" {
		return nil, httpx.ErrValidation("admin 为保留角色代码")
	}
	if in.Name == "" || len(in.Name) > 100 {
		return nil, httpx.ErrValidation("角色名称必填且不超过 100 字")
	}
	var count int64
	s.DB.Model(&model.AppRole{}).Where("code = ?", in.Code).Count(&count)
	if count > 0 {
		return nil, httpx.ErrValidation("角色代码已存在")
	}
	perms, e := validatePermCodes(in.Permissions)
	if e != nil {
		return nil, e
	}
	r := model.AppRole{Code: in.Code, Name: in.Name, Description: in.Description}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&r).Error; err != nil {
			return err
		}
		for _, code := range perms {
			if err := tx.Create(&model.AppRolePermission{RoleID: r.ID, PermCode: code}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, httpx.ErrInternal("创建角色失败")
	}
	s.Resolver.InvalidateRole()
	return s.Get(r.ID)
}

type RoleUpdateInput struct {
	Name        *string  `json:"name"`
	Description *string  `json:"description"`
	Permissions []string `json:"permissions"` // nil keeps current set
}

func (s *RoleService) Update(id uint64, in RoleUpdateInput) (*RoleView, *httpx.AppError) {
	var r model.AppRole
	if err := s.DB.First(&r, id).Error; err != nil {
		return nil, httpx.ErrNotFound("角色不存在")
	}
	if r.Code == "admin" {
		return nil, httpx.ErrForbidden("内置管理员角色不可修改")
	}
	if r.IsBuiltin == 1 {
		if in.Name != nil && *in.Name != r.Name {
			return nil, httpx.ErrValidation("内置角色名称不可修改")
		}
		if in.Description != nil && *in.Description != r.Description {
			return nil, httpx.ErrValidation("内置角色描述不可修改")
		}
	}
	var perms []string
	if in.Permissions != nil {
		var e *httpx.AppError
		perms, e = validatePermCodes(in.Permissions)
		if e != nil {
			return nil, e
		}
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if r.IsBuiltin == 0 {
			if in.Name != nil {
				if *in.Name == "" || len(*in.Name) > 100 {
					return errInvalidRoleName
				}
				r.Name = *in.Name
			}
			if in.Description != nil {
				r.Description = *in.Description
			}
			if err := tx.Save(&r).Error; err != nil {
				return err
			}
		}
		if in.Permissions != nil {
			if err := tx.Where("role_id = ?", r.ID).Delete(&model.AppRolePermission{}).Error; err != nil {
				return err
			}
			for _, code := range perms {
				if err := tx.Create(&model.AppRolePermission{RoleID: r.ID, PermCode: code}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if errors.Is(err, errInvalidRoleName) {
		return nil, httpx.ErrValidation("角色名称必填且不超过 100 字")
	}
	if err != nil {
		return nil, httpx.ErrInternal("更新角色失败")
	}
	s.Resolver.InvalidateRole()
	return s.Get(id)
}

var errInvalidRoleName = errors.New("invalid role name")

func (s *RoleService) Delete(id uint64) *httpx.AppError {
	var r model.AppRole
	if err := s.DB.First(&r, id).Error; err != nil {
		return httpx.ErrNotFound("角色不存在")
	}
	if r.IsBuiltin == 1 {
		return httpx.ErrForbidden("内置角色不可删除")
	}
	var count int64
	s.DB.Model(&model.AppUser{}).Where("role = ?", r.Code).Count(&count)
	if count > 0 {
		return httpx.ErrValidation("角色仍被用户使用，无法删除")
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", id).Delete(&model.AppRolePermission{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.AppRole{}, id).Error
	})
	if err != nil {
		return httpx.ErrInternal("删除角色失败")
	}
	s.Resolver.InvalidateRole()
	return nil
}

type PermissionGroup struct {
	Module      string                `json:"module"`
	ModuleName  string                `json:"module_name"`
	Permissions []model.AppPermission `json:"permissions"`
}

func (s *RoleService) Catalog() []PermissionGroup {
	var perms []model.AppPermission
	s.DB.Order("id ASC").Find(&perms)
	idx := map[string]int{}
	groups := []PermissionGroup{}
	for _, p := range perms {
		i, ok := idx[p.Module]
		if !ok {
			i = len(groups)
			idx[p.Module] = i
			name := model.ModuleNames[p.Module]
			if name == "" {
				name = p.Module
			}
			groups = append(groups, PermissionGroup{Module: p.Module, ModuleName: name})
		}
		groups[i].Permissions = append(groups[i].Permissions, p)
	}
	return groups
}