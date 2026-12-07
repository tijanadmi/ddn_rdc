package repository

import "github.com/tijanadmi/ddn_rdc/models"

type PreparationSaveErrorCode string

const (
	PreparationSaveInvalidRequest   PreparationSaveErrorCode = "invalid_request"
	PreparationSaveInactiveUser     PreparationSaveErrorCode = "unauthenticated"
	PreparationSaveForbidden        PreparationSaveErrorCode = "preparation_forbidden"
	PreparationSaveFieldForbidden   PreparationSaveErrorCode = "field_forbidden"
	PreparationSaveAmbiguous        PreparationSaveErrorCode = "ambiguous_profile"
	PreparationSaveInvalidLock      PreparationSaveErrorCode = "lock_invalid_or_expired"
	PreparationSaveBusy             PreparationSaveErrorCode = "lock_busy"
	PreparationSaveInvalidValue     PreparationSaveErrorCode = "invalid_field_value"
	PreparationSaveInvalidTarget    PreparationSaveErrorCode = "target_not_editable"
	PreparationSaveOriginalConflict PreparationSaveErrorCode = "original_value_conflict"
	PreparationSaveUnavailable      PreparationSaveErrorCode = "service_unavailable"
	PreparationSaveInternal         PreparationSaveErrorCode = "internal_error"
	PreparationSaveCanceled         PreparationSaveErrorCode = "operation_canceled"
	PreparationSaveCommitFailed     PreparationSaveErrorCode = "save_commit_failed"
)

// PreparationSaveError carries safe metadata. A commit failure can leave the
// outcome unknown; OperationID can be used to correlate a persisted audit.
type PreparationSaveError struct {
	Code        PreparationSaveErrorCode
	Conflict    *models.PreparationSaveConflict
	OperationID *string
	Temporary   bool
}

func (e *PreparationSaveError) Error() string { return string(e.Code) }
