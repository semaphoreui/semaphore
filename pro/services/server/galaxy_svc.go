package server

import (
	"errors"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pro_interfaces"
)

type galaxyServiceImpl struct{}

func NewGalaxyService(store db.GalaxyStore, subscription pro_interfaces.SubscriptionService) pro_interfaces.GalaxyService {
	return &galaxyServiceImpl{}
}

func (s *galaxyServiceImpl) IssueTaskToken(task db.Task) (string, error) {
	return "", errors.New("the built-in Galaxy server is only available in PRO")
}
