package repository

import (
	"sync"

	"github.com/Dellmort/webserver/internal/models"
)

type MapRepository struct {
	mu      sync.Mutex
	storage map[int]*models.SiteLinks
}

func New() *MapRepository {
	return &MapRepository{
		storage: map[int]*models.SiteLinks{},
	}
}

func (m *MapRepository) Create(sites map[string]string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ID := len(m.storage) + 1

	m.storage[ID] = &models.SiteLinks{
		ID:    ID,
		Sites: sites,
	}

	return ID, nil
}

func (m *MapRepository) Get(ids []int) []*models.SiteLinks {
	res := make([]*models.SiteLinks, 0, len(ids))

	for _, id := range ids {
		site := m.storage[id]
		if site != nil {
			res = append(res, site)
		}
	}

	return res
}
