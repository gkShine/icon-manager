package service

import (
	"errors"

	"gorm.io/gorm"

	"github.com/icon-manager/backend/internal/auth"
	"github.com/icon-manager/backend/internal/authz"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/model"
	"github.com/icon-manager/backend/internal/validation"
)

type UserService struct {
	DB       *gorm.DB
	Resolver *authz.Resolver
}

func NewUserService(db *gorm.DB, r *authz.Resolver) *UserService {
	return &UserService{DB: db, Resolver: r}
}

type UserView struct {
	model.AppUser
	RoleName string `json:"role_name"`
}

type UserFilter struct {
	Keyword string
	Role    string
	Status  *int8
}

var errLastAdmin = errors.New("last active admin")

func lastAdminError() *httpx.AppError {
	return httpx.ErrValidation("必须保留至少一个启用状态的管理员")
}

func (s *UserService) List(f UserFilter, page, pageSize int) ([]UserView, int64, *httpx.AppError) {
	q := s.DB.Model(&model.AppUser{})
	if f.Keyword != "" {
		like := "%" + f.Keyword + "%"
		q = q.Where("username LIKE ? OR display_name LIKE ?", like, like)
	}
	if f.Role != "" {
		q = q.Where("role = ?", f.Role)
	}
	if f.Status != nil {
		q = q.Where("status = ?", *f.Status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, httpx.ErrInternal("查询用户失败")
	}
	var users []model.AppUser
	if err := q.Order("id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&users).Error; err != nil {
		return nil, 0, httpx.ErrInternal("查询用户失败")
	}
	return s.decorate(users), total, nil
}

func (s *UserService) decorate(users []model.AppUser) []UserView {
	roleNames := map[string]string{}
	var roles []model.AppRole
	s.DB.Find(&roles)
	for _, r := range roles {
		roleNames[r.Code] = r.Name
	}
	views := make([]UserView, 0, len(users))
	for _, u := range users {
		name := roleNames[u.Role]
		if name == "" {
			name = u.Role
		}
		views = append(views, UserView{AppUser: u, RoleName: name})
	}
	return views
}

func (s *UserService) Get(id uint64) (*UserView, *httpx.AppError) {
	var u model.AppUser
	if err := s.DB.First(&u, id).Error; err != nil {
		return nil, httpx.ErrNotFound("用户不存在")
	}
	v := s.decorate([]model.AppUser{u})[0]
	return &v, nil
}

func (s *UserService) checkRole(code string) *httpx.AppError {
	if code == "" {
		return httpx.ErrValidation("role 必填")
	}
	var count int64
	s.DB.Model(&model.AppRole{}).Where("code = ?", code).Count(&count)
	if count == 0 {
		return httpx.ErrValidation("角色不存在")
	}
	return nil
}

type UserCreateInput struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Role        string `json:"role"`
}

func (s *UserService) Create(in UserCreateInput) (*UserView, *httpx.AppError) {
	if !validation.UsernameValid(in.Username) {
		return nil, httpx.ErrValidation("用户名必须为 3-50 位字母、数字、下划线或连字符")
	}
	if !validation.PasswordValid(in.Password) {
		return nil, httpx.ErrValidation("密码至少 8 位，且包含字母和数字")
	}
	if e := s.checkRole(in.Role); e != nil {
		return nil, e
	}
	var count int64
	s.DB.Model(&model.AppUser{}).Where("username = ?", in.Username).Count(&count)
	if count > 0 {
		return nil, httpx.ErrValidation("用户名已存在")
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return nil, httpx.ErrInternal("密码加密失败")
	}
	display := in.DisplayName
	if display == "" {
		display = in.Username
	}
	u := model.AppUser{
		Username: in.Username, PasswordHash: hash, Role: in.Role,
		DisplayName: display, Email: in.Email, Status: 1,
	}
	if err := s.DB.Create(&u).Error; err != nil {
		return nil, httpx.ErrInternal("创建用户失败")
	}
	return s.Get(u.ID)
}

type UserUpdateInput struct {
	DisplayName *string `json:"display_name"`
	Email       *string `json:"email"`
	Role        *string `json:"role"`
	Status      *int8   `json:"status"`
}

func (s *UserService) Update(id uint64, in UserUpdateInput, actorID uint64) (*UserView, *httpx.AppError) {
	var u model.AppUser
	if err := s.DB.First(&u, id).Error; err != nil {
		return nil, httpx.ErrNotFound("用户不存在")
	}
	if id == actorID {
		if in.Role != nil && *in.Role != u.Role {
			return nil, httpx.ErrValidation("不能修改自己的角色")
		}
		if in.Status != nil && *in.Status != u.Status {
			return nil, httpx.ErrValidation("不能修改自己的状态")
		}
	}
	if in.Role != nil && *in.Role != u.Role {
		if e := s.checkRole(*in.Role); e != nil {
			return nil, e
		}
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		losingAdmin := u.Role == "admin" && u.Status == 1 &&
			((in.Role != nil && *in.Role != "admin") || (in.Status != nil && *in.Status != 1))
		if losingAdmin {
			var others int64
			tx.Model(&model.AppUser{}).Where("role = 'admin' AND status = 1 AND id <> ?", id).Count(&others)
			if others == 0 {
				return errLastAdmin
			}
		}
		if in.DisplayName != nil {
			u.DisplayName = *in.DisplayName
		}
		if in.Email != nil {
			u.Email = *in.Email
		}
		if in.Role != nil {
			u.Role = *in.Role
		}
		if in.Status != nil {
			u.Status = *in.Status
		}
		return tx.Save(&u).Error
	})
	if errors.Is(err, errLastAdmin) {
		return nil, lastAdminError()
	}
	if err != nil {
		return nil, httpx.ErrInternal("更新用户失败")
	}
	s.Resolver.InvalidateUser(id)
	return s.Get(id)
}

func (s *UserService) Delete(id, actorID uint64) *httpx.AppError {
	if id == actorID {
		return httpx.ErrValidation("不能删除自己")
	}
	var u model.AppUser
	if err := s.DB.First(&u, id).Error; err != nil {
		return httpx.ErrNotFound("用户不存在")
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if u.Role == "admin" && u.Status == 1 {
			var others int64
			tx.Model(&model.AppUser{}).Where("role = 'admin' AND status = 1 AND id <> ?", id).Count(&others)
			if others == 0 {
				return errLastAdmin
			}
		}
		return tx.Delete(&model.AppUser{}, id).Error
	})
	if errors.Is(err, errLastAdmin) {
		return lastAdminError()
	}
	if err != nil {
		return httpx.ErrInternal("删除用户失败")
	}
	s.Resolver.InvalidateUser(id)
	return nil
}

func (s *UserService) ResetPassword(id uint64, password string) *httpx.AppError {
	var u model.AppUser
	if err := s.DB.First(&u, id).Error; err != nil {
		return httpx.ErrNotFound("用户不存在")
	}
	if !validation.PasswordValid(password) {
		return httpx.ErrValidation("密码至少 8 位，且包含字母和数字")
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return httpx.ErrInternal("密码加密失败")
	}
	if err := s.DB.Model(&u).Update("password_hash", hash).Error; err != nil {
		return httpx.ErrInternal("重置密码失败")
	}
	s.Resolver.InvalidateUser(id)
	return nil
}