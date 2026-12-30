package models

import (
	"regexp"
	"time"
)

const MonthlyHistoryPageSize = 20

type MonthlyHistoryFilter struct{ Year, Month, Commission, Tipd int }

func (f MonthlyHistoryFilter) Valid() bool {
	return f.Year >= 1 && f.Year <= 9999 && f.Month >= 1 && f.Month <= 12 && !(f.Year == 9999 && f.Month == 12) && f.Commission >= 0 && f.Commission <= 8 && f.Tipd >= 0 && f.Tipd <= 4
}

var reportID = regexp.MustCompile("^(0|-?[1-9][0-9]{0,18})$")
var historyID = regexp.MustCompile("^(0|-?[1-9][0-9]{0,37})$")

type MonthlyHistoryKey struct {
	Datizv string `json:"datizv"`
	Tipd   int    `json:"tipd"`
	ID1    string `json:"id1"`
}

func (f MonthlyHistoryFilter) Contains(k MonthlyHistoryKey) bool {
	t, e := time.Parse("2006-01-02T15:04:05", k.Datizv)
	return f.Valid() && e == nil && t.Format("2006-01-02T15:04:05") == k.Datizv && t.Year() == f.Year && int(t.Month()) == f.Month && k.Tipd >= 1 && k.Tipd <= 4 && (f.Tipd == 0 || f.Tipd == k.Tipd) && reportID.MatchString(k.ID1)
}

type MonthlyHistoryDetail struct {
	Key        MonthlyHistoryKey
	ItemID, ID string
}

func (f MonthlyHistoryFilter) Allows(d MonthlyHistoryDetail) bool {
	return f.Contains(d.Key) && historyID.MatchString(d.ID) && (d.ItemID == "" || d.Key.Tipd != 4 && reportID.MatchString(d.ItemID))
}

type MonthlyHistoryPage struct {
	Total       int                   `json:"totalGroups"`
	WithHistory int                   `json:"groupsWithHistory"`
	Events      []MonthlyHistoryEvent `json:"dogadjaji"`
	Next        *MonthlyHistoryKey    `json:"-"`
}

type MonthlyHistoryHeader struct {
	Description         *string  `json:"opis"`
	SelectedCommissions []string `json:"izabraneKomisije"`
	Date                string   `json:"datumIzvestaja"`
	MRC                 *string  `json:"mrc"`
}

type MonthlyHistoryEvent struct {
	Key        MonthlyHistoryKey         `json:"kljuc"`
	Header     MonthlyHistoryHeader      `json:"zaglavlje"`
	Items      []MonthlyHistoryItem      `json:"stavke"`
	Operations []MonthlyHistoryOperation `json:"operacije"`
}

// Display fields consumed by the same T1-T3 row components as the monthly report.
type MonthlyHistoryRow struct {
	Start             *string `json:"vrepoc"`
	End               *string `json:"vrezav"`
	Duration          *string `json:"trajnje"`
	EffectiveDuration *string `json:"effective_traj"`
	ObjectCode        *string `json:"ob_sif"`
	ObjectName        *string `json:"naz_ob"`
	Field             *string `json:"polje_trafo"`
	TypeCode          *string `json:"effective_vrpd"`
	TypeName          *string `json:"effective_naziv_vrpd"`
	Weather           *string `json:"weather_conditions"`
	Cause             *string `json:"uzrok"`
	Reason            *string `json:"razlog"`
}

type MonthlyHistoryItem struct {
	Row    MonthlyHistoryRow `json:"red"`
	ID2    *string           `json:"id2"`
	ID     string            `json:"idPiDd"`
	Object *string           `json:"objekat"`
	Start  *string           `json:"pocetak"`
	End    *string           `json:"kraj"`
	Kind   *string           `json:"vrstaDogadjaja"`
}

type MonthlyHistoryOperation struct {
	ID         string                       `json:"idOperacije"`
	Time       string                       `json:"vreme"`
	User       *string                      `json:"korisnik"`
	Commission PreparationHistoryCommission `json:"komisija"`
	Source     string                       `json:"izvor"`
	Changes    []MonthlyHistoryChange       `json:"izmene"`
}

type MonthlyHistoryChange struct {
	Scope           string              `json:"obuhvat"`
	ItemID          *string             `json:"idPiDd,omitempty"`
	ID              string              `json:"idIstorije"`
	Field           string              `json:"polje"`
	Label           string              `json:"labela"`
	FieldCommission *string             `json:"komisijaPolja,omitempty"`
	Before          MonthlyHistoryValue `json:"prethodno"`
	After           MonthlyHistoryValue `json:"novo"`
}

type MonthlyHistoryValue struct {
	PreparationHistoryValue
	Length *int64 `json:"duzina"`
	Loaded bool   `json:"ucitano"`
}
