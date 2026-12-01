package model

import "time"

type AppRole struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Code        string    `gorm:"size:64;uniqueIndex;not null" json:"code"`
	Name        string    `gorm:"size:100;not null" json:"name"`
	Description string    `gorm:"size:500;not null;default:''" json:"description"`
	IsBuiltin   int8      `gorm:"not null;default:0" json:"is_builtin"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (AppRole) TableName() string { return "app_role" }

type AppPermission struct {
	ID          uint64 `gorm:"primaryKey;autoIncrement" json:"id"`
	Code        string `gorm:"size:64;uniqueIndex;not null" json:"code"`
	Module      string `gorm:"size:32;not null;index:idx_perm_module" json:"module"`
	Name        string `gorm:"size:100;not null" json:"name"`
	Description string `gorm:"size:500;not null;default:''" json:"description"`
	Sort        int    `gorm:"not null;default:0" json:"sort"`
}

func (AppPermission) TableName() string { return "app_permission" }

type AppRolePermission struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	RoleID    uint64    `gorm:"not null;uniqueIndex:uk_role_perm,priority:1" json:"role_id"`
	PermCode  string    `gorm:"size:64;not null;uniqueIndex:uk_role_perm,priority:2" json:"perm_code"`
	CreatedAt time.Time `json:"created_at"`
}

func (AppRolePermission) TableName() string { return "app_role_permission" }

// ModuleNames maps module codes to display labels for the permission matrix.
var ModuleNames = map[string]string{
	"dashboard": "工作台",
	"icon":      "图标",
	"import":    "导入",
	"export":    "导出",
	"library":   "图标库",
	"category":  "分类",
	"tag":       "标签",
	"favorite":  "收藏",
	"source":    "公共图标集",
	"sync":      "同步",
	"user":      "用户",
	"role":      "角色",
	"audit":     "审计",
}

// PermissionCatalog is the authoritative permission list; app_permission is its seeded projection.
func PermissionCatalog() []AppPermission {
	return []AppPermission{
		{Code: "dashboard:view", Module: "dashboard", Name: "查看工作台", Sort: 1},
		{Code: "icon:view", Module: "icon", Name: "查看图标", Sort: 1},
		{Code: "icon:create", Module: "icon", Name: "创建/上传图标", Sort: 2},
		{Code: "icon:update", Module: "icon", Name: "编辑/移动图标", Sort: 3},
		{Code: "icon:delete", Module: "icon", Name: "删除图标", Sort: 4},
		{Code: "import:manage", Module: "import", Name: "导入管理", Sort: 1},
		{Code: "export:view", Module: "export", Name: "查看导出", Sort: 1},
		{Code: "export:create", Module: "export", Name: "创建导出", Sort: 2},
		{Code: "export:download", Module: "export", Name: "下载导出包", Sort: 3},
		{Code: "library:view", Module: "library", Name: "查看图标库", Sort: 1},
		{Code: "library:manage", Module: "library", Name: "管理图标库", Sort: 2},
		{Code: "category:view", Module: "category", Name: "查看分类", Sort: 1},
		{Code: "category:manage", Module: "category", Name: "管理分类", Sort: 2},
		{Code: "tag:view", Module: "tag", Name: "查看标签", Sort: 1},
		{Code: "tag:manage", Module: "tag", Name: "管理标签", Sort: 2},
		{Code: "favorite:use", Module: "favorite", Name: "收藏与最近使用", Sort: 1},
		{Code: "source:browse", Module: "source", Name: "浏览公共图标集", Sort: 1},
		{Code: "source:import", Module: "source", Name: "导入公共图标", Sort: 2},
		{Code: "sync:manage", Module: "sync", Name: "同步管理", Sort: 1},
		{Code: "user:manage", Module: "user", Name: "用户管理", Sort: 1},
		{Code: "role:manage", Module: "role", Name: "角色权限管理", Sort: 1},
		{Code: "audit:view", Module: "audit", Name: "查看审计日志", Sort: 1},
	}
}

type BuiltinRole struct {
	Code        string
	Name        string
	Description string
	Perms       []string // nil means full access (admin bypass)
}

func BuiltinRoles() []BuiltinRole {
	var editor []string
	for _, p := range PermissionCatalog() {
		if p.Code == "user:manage" || p.Code == "role:manage" || p.Code == "audit:view" {
			continue
		}
		editor = append(editor, p.Code)
	}
	return []BuiltinRole{
		{Code: "admin", Name: "管理员", Description: "拥有全部权限，可管理用户、角色与审计", Perms: nil},
		{Code: "editor", Name: "编辑者", Description: "可管理图标资产与导出，不能管理用户/角色/审计", Perms: editor},
		{Code: "viewer", Name: "查看者", Description: "只读浏览与下载，可收藏", Perms: []string{
			"dashboard:view", "icon:view", "library:view", "category:view", "tag:view",
			"export:view", "export:download", "favorite:use", "source:browse",
		}},
	}
}