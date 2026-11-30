package oraclerepo

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

const oracleTestUsernameEnv = "TIS_ORACLE_TEST_USERNAME"

func TestGetUser(t *testing.T) {
	if testRepo == nil {
		t.Skip("requires TIS_ORACLE_TEST=1 with a verified test-only Oracle configuration")
	}
	username := os.Getenv(oracleTestUsernameEnv)
	user, err := testRepo.GetUserByUsername(context.Background(), username)
	require.NoError(t, err)
	require.NotNil(t, user)
	require.Positive(t, user.IDUser)
	require.Equal(t, username, user.Username)
}
