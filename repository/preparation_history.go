package repository

import (
	"context"
	"errors"

	"github.com/tijanadmi/ddn_rdc/models"
)

var (
	ErrInvalidPreparationHistory     = errors.New("invalid preparation history request")
	ErrPreparationHistoryNotFound    = errors.New("preparation history target or row not found")
	ErrInvalidPreparationHistoryData = errors.New("invalid preparation history data")
)

// PreparationHistoryReader is a read-only contract for already authorized PGI
// callers. Both operations independently enforce target visibility in Oracle.
type PreparationHistoryReader interface {
	ListPreparationHistory(ctx context.Context, target models.PreparationHistoryTarget, after *models.PreparationHistoryCursor) (models.PreparationHistoryPage, error)
	GetPreparationHistoryValues(ctx context.Context, target models.PreparationHistoryTarget, historyID string) (models.PreparationHistoryValues, error)
}
