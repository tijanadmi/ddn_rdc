package repository

type PreparationLockErrorCode string

const (
	PreparationForbidden       PreparationLockErrorCode = "preparation_forbidden"
	PreparationLockOccupied    PreparationLockErrorCode = "lock_occupied"
	PreparationLockInvalid     PreparationLockErrorCode = "lock_invalid_or_expired"
	PreparationAmbiguous       PreparationLockErrorCode = "ambiguous_profile"
	PreparationInvalidInput    PreparationLockErrorCode = "invalid_request"
	PreparationLockBusy        PreparationLockErrorCode = "lock_busy"
	PreparationUnavailable     PreparationLockErrorCode = "service_unavailable"
	PreparationInternal        PreparationLockErrorCode = "internal_error"
	PreparationCommitFailed    PreparationLockErrorCode = "lock_commit_failed"
	PreparationProfileChanged  PreparationLockErrorCode = "lock_profile_changed"
	PreparationInvalidOutToken PreparationLockErrorCode = "lock_invalid_out_token"
	PreparationCanceled        PreparationLockErrorCode = "operation_canceled"
)

// PreparationLockError contains only safe classifications, with no driver
// message, SQL text or bind values. Temporary also describes commit failures.
type PreparationLockError struct {
	Code      PreparationLockErrorCode
	Temporary bool
}

func (e *PreparationLockError) Error() string { return string(e.Code) }
