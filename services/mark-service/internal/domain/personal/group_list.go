package personal

import (
	"context"

	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	"go.uber.org/zap"
)

func (s *GroupService) List(ctx context.Context, userID uint, params pnlpagination.Params) ([]*Group, int64, error) {
	s.logger.Info("start List", zap.String("layer", "domain service"))

	return s.repo.List(ctx, userID, params)
}

func (s *GroupService) ListChanges(ctx context.Context, userID uint, since *uint, upTo uint, limit int) (Changes[Group], error) {
	objs, err := s.repo.Get(ctx, userID, since, upTo, limit)
	if err != nil {
		return Changes[Group]{}, err
	}

	return toChanges(objs, upTo, limit), nil
}

func (s *GroupService) Name() string {
	return "groups"
}
