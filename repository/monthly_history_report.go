package repository

import (
	"context"

	"github.com/tijanadmi/ddn_rdc/models"
)

type MonthlyHistoryReader interface {
	ListMonthlyHistoryReport(context.Context, models.MonthlyHistoryFilter, *models.MonthlyHistoryKey) (models.MonthlyHistoryPage, error)
	GetMonthlyHistoryReportValues(context.Context, models.MonthlyHistoryFilter, models.MonthlyHistoryDetail) (models.PreparationHistoryValues, error)
}
