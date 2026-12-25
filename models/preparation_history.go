package models

type PreparationHistoryTarget struct {
	Key PreparationEventKey
	// Empty means event history. A nonempty value selects exactly one physical item.
	ItemID string
}

// PreparationHistoryCursor is the decoded keyset boundary. The HTTP layer
// must validate that its encoded cursor belongs to the requested target.
type PreparationHistoryCursor struct {
	Time        string
	OperationID string
}

type PreparationHistoryValueSummary struct {
	State  string `json:"stanje"`
	Length *int64 `json:"duzina"`
}

type PreparationHistoryValue struct {
	State string  `json:"stanje"`
	Value *string `json:"vrednost"`
	Name  *string `json:"naziv,omitempty"`
}

type PreparationHistoryChange struct {
	ID              string                         `json:"idIstorije"`
	Field           string                         `json:"polje"`
	Label           string                         `json:"labela"`
	FieldCommission *string                        `json:"komisijaPolja,omitempty"`
	Before          PreparationHistoryValueSummary `json:"prethodno"`
	After           PreparationHistoryValueSummary `json:"novo"`
}

type PreparationHistoryCommission struct {
	Code *string `json:"sifra"`
	Name *string `json:"naziv"`
}

type PreparationHistoryOperation struct {
	ID         string                       `json:"idOperacije"`
	Time       string                       `json:"vreme"`
	User       *string                      `json:"korisnik"`
	Commission PreparationHistoryCommission `json:"komisija"`
	Source     string                       `json:"izvor"`
	Changes    []PreparationHistoryChange   `json:"izmene"`
}

type PreparationHistoryPage struct {
	Operations []PreparationHistoryOperation
	Next       *PreparationHistoryCursor
}

type PreparationHistoryValues struct {
	ID     string                  `json:"idIstorije"`
	Before PreparationHistoryValue `json:"prethodno"`
	After  PreparationHistoryValue `json:"novo"`
}
