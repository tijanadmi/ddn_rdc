package oraclerepo

import (
	"context"
	"os"
	"strconv"
	"strings"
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

func TestGetAuthUserByID(t *testing.T) {
	if testRepo == nil {
		t.Skip("requires TIS_ORACLE_TEST=1 with a verified test-only Oracle configuration")
	}

	// Očekivani centralni identitet
	rawID := strings.TrimSpace(
		os.Getenv("TIS_ORACLE_TEST_USER_ID"),
	)

	expectedID, err := strconv.ParseInt(rawID, 10, 64)
	require.NoError(t, err,
		"TIS_ORACLE_TEST_USER_ID must be a valid integer")
	require.Positive(t, expectedID)

	// Očekivano korisničko ime
	expectedUsername := strings.TrimSpace(
		os.Getenv(oracleTestUsernameEnv),
	)
	require.NotEmpty(t, expectedUsername)

	// Očekivane role
	rawRoles, exists := os.LookupEnv("TIS_ORACLE_TEST_ROLES")
	require.True(t, exists,
		"TIS_ORACLE_TEST_ROLES must be defined")

	expectedRoles := []string{}

	if strings.TrimSpace(rawRoles) != "" {
		for _, role := range strings.Split(rawRoles, ",") {
			role = strings.TrimSpace(role)
			require.NotEmpty(t, role,
				"Role code must not be empty")
			expectedRoles = append(expectedRoles, role)
		}
	}

	// Poziv repository metode
	user, err := testRepo.GetAuthUserByID(
		context.Background(),
		expectedID,
	)

	require.NoError(t, err)
	require.NotNil(t, user)

	// Provera identiteta
	require.Equal(t, expectedID, user.IDUser)
	require.Equal(t, expectedUsername, user.Username)

	// Provera rola
	actualRoles := []string{}

	for _, role := range user.Roles {
		actualRoles = append(actualRoles, role.Code)
	}

	require.ElementsMatch(t, expectedRoles, actualRoles)

	t.Logf("ID_USER: %d", user.IDUser)
	t.Logf("Username: %s", user.Username)
	t.Logf("Roles: %v", actualRoles)
}
