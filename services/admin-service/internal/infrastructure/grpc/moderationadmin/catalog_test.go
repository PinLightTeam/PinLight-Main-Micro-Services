package moderationadmin

import (
	"errors"
	"fmt"
	"testing"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	client "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/moderationadmin"
	"github.com/stretchr/testify/require"
)

func TestCatalogErrorMapping(t *testing.T) {
	require.NoError(t, catalogError(nil, "report reason", 9))
	for _, tc := range []struct {
		err    error
		status int
	}{
		{fmt.Errorf("%w: absent", client.ErrCaseNotFound), 404},
		{fmt.Errorf("%w: invalid title", client.ErrInvalidRequest), 422},
		{client.ErrForbidden, 403},
		{client.ErrServiceUnavailable, 503},
	} {
		var domain apperror.DomainError
		require.ErrorAs(t, catalogError(tc.err, "verdict template", 9), &domain)
		require.Equal(t, tc.status, domain.HTTPStatus())
	}
	unknown := errors.New("unexpected storage failure")
	require.ErrorIs(t, catalogError(unknown, "report reason", 9), unknown)
}
