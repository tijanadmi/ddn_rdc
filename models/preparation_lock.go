package models

// PreparationLockPeriod identifies the first calendar day of the selected month.
type PreparationLockPeriod struct {
	Year  int `json:"year"`
	Month int `json:"month"`
}

type PreparationLockOwner struct {
	FullName string `json:"fullName"`
}

type PreparationLockStatus struct {
	Period           PreparationLockPeriod `json:"period"`
	Locked           bool                  `json:"locked"`
	Owner            *PreparationLockOwner `json:"owner"`
	ExpiresInSeconds *int                  `json:"expiresInSeconds"`
}

// PreparationLockAcquisition is returned only after a successful commit.
type PreparationLockAcquisition struct {
	PreparationLockStatus
	LockToken string `json:"lockToken"`
}
