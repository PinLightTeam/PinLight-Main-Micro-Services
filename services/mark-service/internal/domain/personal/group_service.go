package personal

import (
	pnldbtx "github.com/PinLightTeam/pnl-pkg/infrastructure/database/txmanager"
	"go.uber.org/zap"
)

type GroupService struct {
	repo         GroupRepository
	revisionRepo RevisionRepository
	tx           pnldbtx.TxManager
	logger       *zap.Logger
}

func NewGroupService(repo GroupRepository, revisionRepo RevisionRepository, tx pnldbtx.TxManager, logger *zap.Logger) *GroupService {
	return &GroupService{
		repo:         repo,
		revisionRepo: revisionRepo,
		tx:           tx,
		logger:       logger,
	}
}
