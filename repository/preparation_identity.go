package repository

import (
	"context"
	"errors"

	"github.com/tijanadmi/ddn_rdc/models"
)

const MaxPreparationIdentityID int64 = 1<<53 - 1
const PreparationIdentityMismatchCode = "preparation_identity_mismatch"

var ErrPreparationIdentityMismatch = errors.New(PreparationIdentityMismatchCode)

type PreparationIdentity struct {
	IDUser, IDKor, IDSKom int64
}

func (expected PreparationIdentity) Matches(profile models.PGIMonthlyAuthorization) bool {
	return expected.IDUser == profile.IDUser && expected.IDKor == int64(profile.IDKor) && expected.IDSKom == int64(profile.IDSKom)
}

type preparationIdentityKey struct{}

// WithPreparationIdentity carries an HTTP precondition, never an authorization grant.
func WithPreparationIdentity(ctx context.Context, expected PreparationIdentity) context.Context {
	return context.WithValue(ctx, preparationIdentityKey{}, expected)
}

func ExpectedPreparationIdentity(ctx context.Context) (PreparationIdentity, bool) {
	expected, ok := ctx.Value(preparationIdentityKey{}).(PreparationIdentity)
	return expected, ok
}
