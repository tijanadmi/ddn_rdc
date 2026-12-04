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

func TestGetPGIMonthlyAuthorizationIntegration(t *testing.T) {
	if testRepo == nil {
		t.Skip("requires TIS_ORACLE_TEST=1 with a verified test-only Oracle configuration")
	}

	expectedID, err := strconv.ParseInt(
		strings.TrimSpace(os.Getenv("TIS_ORACLE_TEST_USER_ID")),
		10, 64,
	)
	require.NoError(t, err)
	require.Positive(t, expectedID)

	expectedIDKor, err := strconv.Atoi(
		os.Getenv("TIS_ORACLE_TEST_ID_KOR"),
	)
	require.NoError(t, err)
	require.Positive(t, expectedIDKor)

	expectedIDSKom, err := strconv.Atoi(
		os.Getenv("TIS_ORACLE_TEST_ID_S_KOM"),
	)
	require.NoError(t, err)
	require.Positive(t, expectedIDSKom)

	expectedTISSifra := os.Getenv("TIS_ORACLE_TEST_TIS_SIFRA")
	expectedSifraKom := os.Getenv("TIS_ORACLE_TEST_SIFRA_KOM")
	expectedNazivKom := os.Getenv("TIS_ORACLE_TEST_NAZIV_KOM")

	require.NotEmpty(t, expectedTISSifra)
	require.NotEmpty(t, expectedSifraKom)
	require.NotEmpty(t, expectedNazivKom)

	profile, err := testRepo.GetPGIMonthlyAuthorization(
		context.Background(),
		expectedID,
	)

	require.NoError(t, err)
	require.NotNil(t, profile)

	require.Equal(t, expectedID, profile.IDUser)
	require.Equal(t, expectedIDKor, profile.IDKor)
	require.Equal(t, expectedTISSifra, profile.TISSifra)
	require.Equal(t, expectedIDSKom, profile.IDSKom)
	require.Equal(t, expectedSifraKom, profile.SifraKom)
	require.Equal(t, expectedNazivKom, profile.NazivKom)

	t.Logf("ID_USER: %d", profile.IDUser)
	t.Logf("ID_KOR: %d", profile.IDKor)
	t.Logf("TIS_SIFRA: %s", profile.TISSifra)
	t.Logf("ID_S_KOM: %d", profile.IDSKom)
	t.Logf("SIFRA_KOM: %s", profile.SifraKom)
	t.Logf("NAZIV_KOM: %s", profile.NazivKom)
}
