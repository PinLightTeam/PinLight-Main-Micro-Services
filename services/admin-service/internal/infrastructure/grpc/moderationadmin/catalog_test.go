package moderationadmin

import (
	"errors"
	"fmt"
	"testing"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlclient "github.com/PinLightTeam/pnl-pkg/grpcclients/moderationadmin"
	"github.com/stretchr/testify/require"
)

func TestCatalogErrorMapping(t *testing.T) {
	require.NoError(t, catalogError(nil, "report reason", 9))
	for _, tc := range []struct {
		err    error
		status int
	}{
		{fmt.Errorf("%w: absent", pnlclient.ErrCaseNotFound), 404},
		{fmt.Errorf("%w: invalid title", pnlclient.ErrInvalidRequest), 422},
		{pnlclient.ErrForbidden, 403},
		{pnlclient.ErrServiceUnavailable, 503},
	} {
		var domain pnlapperror.DomainError
		require.ErrorAs(t, catalogError(tc.err, "verdict template", 9), &domain)
		require.Equal(t, tc.status, domain.HTTPStatus())
	}
	unknown := errors.New("unexpected storage failure")
	require.ErrorIs(t, catalogError(unknown, "report reason", 9), unknown)
}
