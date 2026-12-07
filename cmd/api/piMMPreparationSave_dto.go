package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/tijanadmi/ddn_rdc/models"
)

var errInvalidPreparationSaveJSON = errors.New("invalid preparation save JSON")
var preparationSaveDecimalID = regexp.MustCompile(`^(0|-?[1-9][0-9]{0,18})$`)

// Decode each object using its exact field names, with presence tracked
// independently of value. Decoder.DisallowUnknownFields alone accepts
// duplicate and case-insensitive field names.
func decodePreparationSaveObject(raw []byte, fields map[string]any, required ...string) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	start, err := decoder.Token()
	if err != nil || start != json.Delim('{') {
		return errInvalidPreparationSaveJSON
	}
	seen := make(map[string]bool, len(fields))
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return errInvalidPreparationSaveJSON
		}
		name, ok := key.(string)
		target, known := fields[name]
		if !ok || !known || seen[name] {
			return errInvalidPreparationSaveJSON
		}
		seen[name] = true
		var value json.RawMessage
		if decoder.Decode(&value) != nil || json.Unmarshal(value, target) != nil {
			return errInvalidPreparationSaveJSON
		}
		if bytes.Equal(value, []byte("null")) {
			// The only nullable members are the original and new values.
			if _, nullable := target.(**string); !nullable {
				return errInvalidPreparationSaveJSON
			}
		}
	}
	if end, err := decoder.Token(); err != nil || end != json.Delim('}') {
		return errInvalidPreparationSaveJSON
	}
	if _, err := decoder.Token(); err != io.EOF {
		return errInvalidPreparationSaveJSON
	}
	for _, name := range required {
		if !seen[name] {
			return errInvalidPreparationSaveJSON
		}
	}
	return nil
}

type preparationSaveChangeDTO models.PreparationFieldChange

func (c *preparationSaveChangeDTO) UnmarshalJSON(raw []byte) error {
	return decodePreparationSaveObject(raw, map[string]any{
		"polje": &c.Field, "original": &c.Original, "novo": &c.New,
	}, "polje", "original", "novo")
}

type preparationSaveKeyDTO models.PreparationEventKey

func (k *preparationSaveKeyDTO) UnmarshalJSON(raw []byte) error {
	return decodePreparationSaveObject(raw, map[string]any{
		"datizv": &k.Datizv, "id_s_tipd": &k.Tipd, "id1": &k.ID1,
	}, "datizv", "id_s_tipd", "id1")
}

type preparationSaveItemDTO struct {
	id      string
	changes []preparationSaveChangeDTO
}

func (i *preparationSaveItemDTO) UnmarshalJSON(raw []byte) error {
	return decodePreparationSaveObject(raw, map[string]any{
		"id_pi_dd": &i.id, "izmene": &i.changes,
	}, "id_pi_dd")
}

type preparationSaveEventDTO struct {
	key     preparationSaveKeyDTO
	changes []preparationSaveChangeDTO
	items   []preparationSaveItemDTO
}

func (e *preparationSaveEventDTO) UnmarshalJSON(raw []byte) error {
	return decodePreparationSaveObject(raw, map[string]any{
		"kljuc": &e.key, "izmene": &e.changes, "stavke": &e.items,
	}, "kljuc")
}

// encoding/json replaces malformed UTF-8 and lone surrogate escapes. Check
// both before parsing so that values are never silently rewritten.
func validPreparationSaveUnicode(raw []byte) bool {
	if !utf8.Valid(raw) {
		return false
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] != '\\' {
			continue
		}
		i++
		if i >= len(raw) {
			return false
		}
		if raw[i] != 'u' {
			continue
		}
		if i+4 >= len(raw) {
			return false
		}
		unit, err := strconv.ParseUint(string(raw[i+1:i+5]), 16, 16)
		if err != nil {
			return false
		}
		i += 4
		if unit >= 0xD800 && unit <= 0xDBFF {
			if i+6 >= len(raw) || raw[i+1] != '\\' || raw[i+2] != 'u' {
				return false
			}
			low, err := strconv.ParseUint(string(raw[i+3:i+7]), 16, 16)
			if err != nil || low < 0xDC00 || low > 0xDFFF {
				return false
			}
			i += 6
		} else if unit >= 0xDC00 && unit <= 0xDFFF {
			return false
		}
	}
	return true
}

func decodePreparationSaveBatch(raw []byte) (models.PreparationSaveBatch, error) {
	var batch models.PreparationSaveBatch
	var events []preparationSaveEventDTO
	if !validPreparationSaveUnicode(raw) {
		return batch, errInvalidPreparationSaveJSON
	}
	err := decodePreparationSaveObject(raw, map[string]any{
		"year": &batch.Period.Year, "month": &batch.Period.Month, "tipd": &batch.Tipd,
		"lockToken": &batch.LockToken, "dogadjaji": &events,
	}, "year", "month", "tipd", "lockToken", "dogadjaji")
	if err != nil || !validPreparationLockPeriod(batch.Period) || batch.Tipd < 1 || batch.Tipd > 4 ||
		!validHTTPPreparationLockToken(batch.LockToken) {
		return models.PreparationSaveBatch{}, errInvalidPreparationSaveJSON
	}
	batch.Events = make([]models.PreparationEventChanges, 0, len(events))
	eventKeys := make(map[models.PreparationEventKey]bool, len(events))
	itemIDs := make(map[string]bool)
	for _, dto := range events {
		key := models.PreparationEventKey(dto.key)
		const layout = "2006-01-02T15:04:05"
		date, err := time.Parse(layout, key.Datizv)
		if err != nil || date.Format(layout) != key.Datizv || date.Year() != batch.Period.Year ||
			int(date.Month()) != batch.Period.Month || key.Tipd != batch.Tipd ||
			!preparationSaveDecimalID.MatchString(key.ID1) || eventKeys[key] || (batch.Tipd == 4 && len(dto.items) != 0) {
			return models.PreparationSaveBatch{}, errInvalidPreparationSaveJSON
		}
		eventKeys[key] = true
		changes, ok := preparationSaveChanges(dto.changes)
		if !ok {
			return models.PreparationSaveBatch{}, errInvalidPreparationSaveJSON
		}
		event := models.PreparationEventChanges{Key: key, Changes: changes}
		for _, item := range dto.items {
			changes, ok := preparationSaveChanges(item.changes)
			if !ok || !preparationSaveDecimalID.MatchString(item.id) || itemIDs[item.id] {
				return models.PreparationSaveBatch{}, errInvalidPreparationSaveJSON
			}
			itemIDs[item.id] = true
			event.Items = append(event.Items, models.PreparationItemChanges{IDPiDD: item.id, Changes: changes})
		}
		batch.Events = append(batch.Events, event)
	}
	return batch, nil
}

func preparationSaveChanges(input []preparationSaveChangeDTO) ([]models.PreparationFieldChange, bool) {
	output := make([]models.PreparationFieldChange, 0, len(input))
	seen := make(map[models.PreparationSaveField]bool, len(input))
	for _, change := range input {
		switch change.Field {
		case models.PreparationSaveChoice, models.PreparationSaveText, models.PreparationSaveT4Description,
			models.PreparationSaveDescription, models.PreparationSaveNote, models.PreparationSaveEventType, models.PreparationSaveDuration:
		default:
			return nil, false
		}
		if seen[change.Field] {
			return nil, false
		}
		seen[change.Field] = true
		output = append(output, models.PreparationFieldChange(change))
	}
	return output, true
}
