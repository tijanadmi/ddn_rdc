package oraclerepo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetUser(t *testing.T) {
	if testRepo == nil {
		t.Skip("requires TIS_ORACLE_TEST=1 with a verified test-only Oracle configuration")
	}
	const username = "test"
	user1, err := testRepo.GetUserByUsername(context.Background(), username)
	require.NoError(t, err)
	require.NotEmpty(t, user1)

	require.Equal(t, user1.Username, username)

	//hashedPassword, _ := util.HashPassword(testUser.Password)

	// if err != nil {
	// 	return 0, err
	// }
	//hashPassword,_:=util.HashPassword(testUser.Password)
	//require.NotEqual(t, user1.Password, string(hashedPassword))
	//err=util.CheckPassword(user1.Password, string(hashedPassword))
	//require.NoError(t, err)
}
