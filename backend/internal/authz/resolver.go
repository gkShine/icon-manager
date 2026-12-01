package authz

import (
	"sync"
	"time"

	"gorm.io/gorm"

	"github.com/icon-manager/backend/internal/model"
)

const cacheTTL = 30 * time.Second

// Snapshot is the DB truth for a user, independent of stale JWT claims.
type Snapshot struct {
	Exists   bool
	Username string
	Role     string
	Status   int8
	Perms    map[string]bool
}

func (s Snapshot) Has(code string) bool { return s.Perms[code] }

func (s Snapshot) IsAdmin() bool { return s.Exists && s.Role == "admin" }

type entry struct {
	snap      Snapshot
	fetchedAt time.Time
}

type Resolver struct {
	db    *gorm.DB
	mu    sync.Mutex
	snaps map[uint64]entry
}

func NewResolver(db *gorm.DB) *Resolver {
	return &Resolver{db: db, snaps: map[uint64]entry{}}
}

func (r *Resolver) Snapshot(userID uint64) Snapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	if e, ok := r.snaps[userID]; ok && time.Since(e.fetchedAt) < cacheTTL {
		return e.snap
	}
	snap := r.load(userID)
	r.snaps[userID] = entry{snap: snap, fetchedAt: time.Now()}
	return snap
}

func (r *Resolver) load(userID uint64) Snapshot {
	var u model.AppUser
	if err := r.db.First(&u, userID).Error; err != nil {
		return Snapshot{}
	}
	snap := Snapshot{Exists: true, Username: u.Username, Role: u.Role, Status: u.Status, Perms: map[string]bool{}}
	if u.Role == "admin" {
		for _, p := range model.PermissionCatalog() {
			snap.Perms[p.Code] = true
		}
		return snap
	}
	var role model.AppRole
	if err := r.db.Where("code = ?", u.Role).First(&role).Error; err != nil {
		return snap
	}
	var rps []model.AppRolePermission
	r.db.Where("role_id = ?", role.ID).Find(&rps)
	for _, rp := range rps {
		snap.Perms[rp.PermCode] = true
	}
	return snap
}

func (r *Resolver) InvalidateUser(userID uint64) {
	r.mu.Lock()
	delete(r.snaps, userID)
	r.mu.Unlock()
}

// InvalidateRole clears all snapshots: a role edit affects every holder.
func (r *Resolver) InvalidateRole() {
	r.mu.Lock()
	r.snaps = map[uint64]entry{}
	r.mu.Unlock()
}