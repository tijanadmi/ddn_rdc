package oraclerepo

import (
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

const preparationSaveDateLayout = "2006-01-02T15:04:05"

var preparationChoiceColumns = map[string]string{
	"1": "KOM1", "2": "KOM2", "3": "KOM3", "4": "KOM4", "5": "KOM5", "6": "KOM6", "7": "KOM7", "8": "KOM8",
}

type preparationItemColumns struct{ note, eventType, duration string }

var preparationCommissionItemColumns = map[string]preparationItemColumns{
	"2": {"NAPOMENA_ZAM", "ID_S_VRPD_ZAM", ""},
	"3": {"NAPOMENA_VNO", "ID_S_VRPD_VNO", "TRAJ_VNO"},
	"4": {"NAPOMENA_DV", "ID_S_VRPD_DV", "TRAJ_DV"},
}

func preparationSaveColumn(field models.PreparationSaveField, commission string, tipd int, item bool) string {
	choice := preparationChoiceColumns[commission]
	if choice == "" || tipd < 1 || tipd > 4 {
		return ""
	}
	if !item {
		switch {
		case field == models.PreparationSaveChoice:
			return choice
		case field == models.PreparationSaveText && commission == "2":
			return "TEKST"
		case field == models.PreparationSaveT4Description && commission == "2" && tipd == 4:
			return "OPIST4"
		}
		return ""
	}
	if tipd == 4 {
		return ""
	}
	columns := preparationCommissionItemColumns[commission]
	switch field {
	case models.PreparationSaveDescription:
		if commission == "2" {
			return "OPIS"
		}
	case models.PreparationSaveNote:
		return columns.note
	case models.PreparationSaveEventType:
		return columns.eventType
	case models.PreparationSaveDuration:
		return columns.duration
	}
	return ""
}

// Oracle NUMBER keys are bound as validated decimal text and converted in SQL.
func validPreparationSaveID(value string, digits int) bool {
	magnitude, negative := strings.CutPrefix(value, "-")
	return len(magnitude) <= digits && asciiDigits(magnitude) &&
		(magnitude[0] != '0' || (!negative && len(magnitude) == 1))
}

func asciiDigits(value string) bool {
	if value == "" {
		return false
	}
	for i := range len(value) {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}

func comparePreparationSaveID(a, b string) int {
	aMagnitude, aNegative := strings.CutPrefix(a, "-")
	bMagnitude, bNegative := strings.CutPrefix(b, "-")
	if aNegative != bNegative {
		if aNegative {
			return -1
		}
		return 1
	}
	order := len(aMagnitude) - len(bMagnitude)
	if order == 0 {
		order = strings.Compare(aMagnitude, bMagnitude)
	}
	if aNegative {
		return -order
	}
	return order
}

func validPreparationSaveValue(field models.PreparationSaveField, value *string, tipd int) bool {
	if value == nil {
		return field != models.PreparationSaveText
	}
	text := *value
	if text == "" || !utf8.ValidString(text) {
		return false
	}
	switch field {
	case models.PreparationSaveChoice:
		return text == "0" || text == "1"
	case models.PreparationSaveText:
		return strings.TrimSpace(text) != ""
	case models.PreparationSaveDescription, models.PreparationSaveNote:
		return len(text) <= 3000
	case models.PreparationSaveT4Description:
		return len(text) <= 255
	case models.PreparationSaveEventType:
		return validPreparationSaveID(text, 38)
	case models.PreparationSaveDuration:
		first, last, ok := strings.Cut(text, ":")
		if !ok || len(text) > 8 || !asciiDigits(first) || len(last) != 2 || !asciiDigits(last) {
			return false
		}
		value, _ := strconv.Atoi(last)
		switch tipd {
		case 1:
			hours, _ := strconv.Atoi(first)
			return len(first) == 2 && value <= 59 && (hours < 24 || (hours == 24 && value == 0))
		case 2:
			return value <= 59
		case 3:
			return value <= 23
		}
	}
	return false
}

func validatePreparationSaveBatch(batch models.PreparationSaveBatch) error {
	if _, err := preparationLockDate(batch.Period); err != nil || batch.Tipd < 1 || batch.Tipd > 4 {
		return saveError(repository.PreparationSaveInvalidRequest)
	}
	if !validPreparationLockToken(batch.LockToken) {
		return saveError(repository.PreparationSaveInvalidLock)
	}
	events := make(map[models.PreparationEventKey]bool)
	items := make(map[string]bool)
	for _, event := range batch.Events {
		date, err := time.Parse(preparationSaveDateLayout, event.Key.Datizv)
		if err != nil || date.Format(preparationSaveDateLayout) != event.Key.Datizv ||
			date.Year() != batch.Period.Year || int(date.Month()) != batch.Period.Month ||
			event.Key.Tipd != batch.Tipd || !validPreparationSaveID(event.Key.ID1, 19) ||
			events[event.Key] || (batch.Tipd == 4 && len(event.Items) != 0) || duplicatePreparationSaveFields(event.Changes) {
			return saveError(repository.PreparationSaveInvalidRequest)
		}
		events[event.Key] = true
		for _, item := range event.Items {
			if !validPreparationSaveID(item.IDPiDD, 19) || items[item.IDPiDD] || duplicatePreparationSaveFields(item.Changes) {
				return saveError(repository.PreparationSaveInvalidRequest)
			}
			items[item.IDPiDD] = true
		}
	}
	return nil
}

func duplicatePreparationSaveFields(changes []models.PreparationFieldChange) bool {
	seen := make(map[models.PreparationSaveField]bool)
	for _, change := range changes {
		if seen[change.Field] {
			return true
		}
		seen[change.Field] = true
	}
	return false
}

func changedPreparationSaveValue(change models.PreparationFieldChange) bool {
	if change.New == nil || change.Original == nil {
		return change.New != change.Original
	}
	return *change.New != *change.Original
}
