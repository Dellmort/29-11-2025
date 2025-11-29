package domain

import "github.com/Dellmort/webserver/internal/models"

type Storage interface {
	Create(sites map[string]string) (int, error)
	Get(ids []int) []*models.SiteLinks
}
