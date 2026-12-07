package models

type PreparationSaveField string

const (
	PreparationSaveChoice        PreparationSaveField = "izborKomisije"
	PreparationSaveText          PreparationSaveField = "tekst"
	PreparationSaveT4Description PreparationSaveField = "opisT4"
	PreparationSaveDescription   PreparationSaveField = "opis"
	PreparationSaveNote          PreparationSaveField = "napomena"
	PreparationSaveEventType     PreparationSaveField = "vrstaDogadjaja"
	PreparationSaveDuration      PreparationSaveField = "trajanje"
)

// An absent field has no change entry. A nil value in an entry represents SQL
// NULL; a non-nil empty original is allowed for an Oracle EMPTY_CLOB.
type PreparationFieldChange struct {
	Field    PreparationSaveField
	Original *string
	New      *string
}

type PreparationItemChanges struct {
	IDPiDD  string
	Changes []PreparationFieldChange
}

type PreparationEventChanges struct {
	Key     PreparationEventKey
	Changes []PreparationFieldChange
	Items   []PreparationItemChanges
}

type PreparationSaveBatch struct {
	Period    PreparationLockPeriod
	Tipd      int
	LockToken string
	Events    []PreparationEventChanges
}

type PreparationSaveResult struct {
	OperationID   *string `json:"idOperacije"`
	EventsChanged int     `json:"izmenjenoDogadjaja"`
	ItemsChanged  int     `json:"izmenjenoStavki"`
	FieldsChanged int     `json:"izmenjenoPolja"`
}

type PreparationSaveConflict struct {
	Key    PreparationEventKey  `json:"kljuc"`
	IDPiDD *string              `json:"id_pi_dd"`
	Field  PreparationSaveField `json:"polje"`
}

type PreparationEventType struct {
	ID    string `json:"id"`
	Sifra string `json:"sifra"`
	Naziv string `json:"naziv"`
}
