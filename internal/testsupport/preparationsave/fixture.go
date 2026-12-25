// Package preparationsave provides safeguards for Oracle integration test callers.
package preparationsave

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/tijanadmi/ddn_rdc/models"
)

const TargetHost = "emsdb19ctest"

type Queryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// VerifyTED must also be called on a separately pinned Forms simulation connection.
func VerifyTED(ctx context.Context, db Queryer, target string) error {
	if !strings.EqualFold(target, TargetHost) {
		return errors.New("TIS_ORACLE_TEST_LOCK_TARGET must identify EMSDB19CTEST")
	}
	var actual [6]string
	err := db.QueryRowContext(ctx, `SELECT
  SYS_CONTEXT('USERENV','DB_NAME'),
  SYS_CONTEXT('USERENV','DB_UNIQUE_NAME'),
  SYS_CONTEXT('USERENV','CON_NAME'),
  SYS_CONTEXT('USERENV','SERVICE_NAME'),
  SYS_CONTEXT('USERENV','SERVER_HOST'),
  SYS_CONTEXT('USERENV','SESSION_USER') FROM DUAL`).Scan(&actual[0], &actual[1], &actual[2], &actual[3], &actual[4], &actual[5])
	if err != nil {
		return errors.New("Oracle safety preflight failed")
	}
	expected := [...]struct{ name, value string }{
		{"DB_NAME", "EMSDB"}, {"DB_UNIQUE_NAME", "emscdb"}, {"CON_NAME", "EMSDB"},
		{"SERVICE_NAME", "emsdb.ems.local"}, {"SERVER_HOST", TargetHost}, {"SESSION_USER", "TED"},
	}
	for i, field := range expected {
		if !strings.EqualFold(actual[i], field.value) {
			return fmt.Errorf("unexpected Oracle %s; refusing mutation", field.name)
		}
	}
	return nil
}

type Suite string

const (
	Repository Suite = "REPOSITORY"
	HTTP       Suite = "HTTP"
)

var ErrOptInRequired = errors.New("explicit Oracle save integration opt-in required")

type Config struct {
	Period   string
	RunID    string
	Username string
	Target   string
}

func ReadConfig(suite Suite) (Config, error) {
	if suite != Repository && suite != HTTP {
		return Config{}, errors.New("unknown save integration suite")
	}
	prefix := "TIS_ORACLE_TEST_PREP_SAVE"
	if os.Getenv("TIS_ORACLE_TEST") != "1" || os.Getenv(prefix) != "1" || os.Getenv(prefix+"_"+string(suite)) != "1" {
		return Config{}, ErrOptInRequired
	}
	if os.Getenv(prefix+"_REPOSITORY") == "1" && os.Getenv(prefix+"_HTTP") == "1" {
		return Config{}, errors.New("select only one save integration suite")
	}
	config := Config{
		Period: os.Getenv(prefix + "_PERIOD"), RunID: os.Getenv(prefix + "_RUN_ID"),
		Username: os.Getenv("TIS_ORACLE_TEST_USERNAME"), Target: os.Getenv("TIS_ORACLE_TEST_LOCK_TARGET"),
	}
	period := "2099-06"
	if suite == HTTP {
		period = "2099-07"
	}
	if config.Period != period {
		return Config{}, errors.New("save integration suite requires its reserved month")
	}
	if !strings.EqualFold(config.Target, TargetHost) {
		return Config{}, errors.New("invalid save integration target")
	}
	if err := validateRunID(config.RunID); err != nil {
		return Config{}, err
	}
	if !slices.ContainsFunc(profiles[:], func(p Profile) bool { return strings.EqualFold(p.Username, config.Username) }) {
		return Config{}, errors.New("save integration requires an approved test username")
	}
	return config, nil
}

func validateRunID(value string) error {
	stamp, err := time.Parse("20060102150405", value)
	if err != nil || stamp.Year() < 1 || stamp.Format("20060102150405") != value {
		return errors.New("run identifier must be a valid YYYYMMDDHHMMSS timestamp")
	}
	return nil
}

type Profile struct {
	UserID       int64
	Username     string
	TIS          string
	KorID        int
	CommissionID int
}

var profiles = [...]Profile{
	{1, "tijana.dmitrovic", "PIME16", 311, 2},
	{3, "vladimir.krnajski", "PIME10", 288, 2},
	{2, "slavenko.davidovic", "TD0016", 92, 3},
	{4, "milos.micic", "TD0011", 10, 4},
}

type ProfileStore interface {
	GetAuthUserByID(context.Context, int64) (*models.AuthUser, error)
	GetPGIMonthlyAuthorization(context.Context, int64) (*models.PGIMonthlyAuthorization, error)
}

func CheckProfiles(ctx context.Context, store ProfileStore) ([]Profile, error) {
	for _, expected := range profiles {
		user, err := store.GetAuthUserByID(ctx, expected.UserID)
		if err != nil || user == nil || user.IDUser != expected.UserID ||
			!strings.EqualFold(user.Username, expected.Username) ||
			!slices.ContainsFunc(user.Roles, func(role models.Role) bool { return role.Code == "PGI" }) {
			return nil, fmt.Errorf("test identity unavailable for ID_USER %d", expected.UserID)
		}
		p, err := store.GetPGIMonthlyAuthorization(ctx, expected.UserID)
		if err != nil || p == nil || p.IDUser != expected.UserID || p.IDKor != expected.KorID ||
			p.IDSKom != expected.CommissionID || p.TISSifra != expected.TIS {
			return nil, fmt.Errorf("unexpected PGI test profile for ID_USER %d", expected.UserID)
		}
	}
	return slices.Clone(profiles[:]), nil
}

type Group struct {
	DatIzv string `json:"datizv"`
	Point  int    `json:"tipd"`
	ID1    string `json:"id1"`
}

type Item struct {
	Group    Group   `json:"group"`
	ID       string  `json:"id_pi_dd"`
	Start    *string `json:"vrepoc"`
	DetailID *string `json:"id2"`
	end      *string
	duration *string
}

type Manifest struct {
	Period       string   `json:"period"`
	RunID        string   `json:"runId"`
	Groups       []Group  `json:"groups"`
	Items        []Item   `json:"items"`
	OperationIDs []string `json:"operationIds"`
}

const fixtureGroupCount = 6
const fixtureItemCount = 7

func fixtureItems(groups []Group) []Item {
	items := make([]Item, 0, fixtureItemCount)
	for i, groupIndex := range [fixtureItemCount]int{0, 0, 1, 2, 3, 4, 5} {
		item := Item{Group: groups[groupIndex]}
		if item.Group.Point != 4 {
			start := item.Group.DatIzv[:10] + fmt.Sprintf("T05:%02d:00", i+1)
			item.Start = &start
		}
		if item.Group.Point == 3 {
			report, err := time.Parse(dateTimeLayout, item.Group.DatIzv)
			if err != nil {
				panic("invalid generated fixture group date")
			}
			reportDay := report.Truncate(24 * time.Hour)
			start := reportDay.AddDate(0, 0, -1)
			duration := "2:00"
			if item.Group.ID1 == "93" {
				start = start.Add(5*time.Hour + 4*time.Minute)
				end := reportDay.Add(7*time.Hour + 4*time.Minute).Format(dateTimeLayout)
				item.end = &end
				duration = "1:02"
			}
			startText := start.Format(dateTimeLayout)
			item.Start = &startText
			item.duration = &duration
		}
		if i == 1 {
			detail := "2"
			item.DetailID = &detail
		}
		items = append(items, item)
	}
	return items
}

const dateTimeLayout = "2006-01-02T15:04:05"
const sqlDateTime = `'YYYY-MM-DD"T"HH24:MI:SS'`

func fixtureReportDate(month time.Time, day, index int, cfg Config) time.Time {
	stamp := month.AddDate(0, 0, day-1)
	if cfg.Period == "2099-07" && cfg.RunID == "20261221122515" {
		return stamp.Add(8*time.Hour + 12*time.Minute + time.Duration(index+1)*time.Second)
	}
	return stamp
}

// ReadManifest verifies the fixture before a suite acquires its first lock.
func ReadManifest(ctx context.Context, db Queryer, cfg Config) (*Manifest, error) {
	if cfg.Period != "2099-06" && cfg.Period != "2099-07" {
		return nil, errors.New("invalid save fixture period")
	}
	if err := validateRunID(cfg.RunID); err != nil {
		return nil, err
	}
	if err := VerifyTED(ctx, db, cfg.Target); err != nil {
		return nil, err
	}
	month, _ := time.Parse("2006-01", cfg.Period)
	next := month.AddDate(0, 1, 0)
	manifest := &Manifest{Period: cfg.Period, RunID: cfg.RunID, OperationIDs: []string{}}
	var count int
	for _, inventory := range []struct {
		table string
		count int
	}{{"PI_DDD", fixtureGroupCount}, {"PI_DD", fixtureItemCount}} {
		err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM PGI."+inventory.table+
			" WHERE DATIZV >= TO_DATE(:1,'YYYY-MM-DD') AND DATIZV < TO_DATE(:2,'YYYY-MM-DD')",
			month.Format(time.DateOnly), next.Format(time.DateOnly)).Scan(&count)
		if err != nil || count != inventory.count {
			return nil, errors.New("unexpected save fixture inventory")
		}
	}
	for _, query := range []string{
		"SELECT COUNT(*) FROM PGI.PI_MM_LOCK WHERE PERIOD = TO_DATE(:1,'YYYY-MM-DD')",
		"SELECT COUNT(*) FROM PGI.PI_DDD_HIST WHERE DATIZV >= TO_DATE(:1,'YYYY-MM-DD') AND DATIZV < TO_DATE(:2,'YYYY-MM-DD')",
	} {
		args := []any{month.Format(time.DateOnly)}
		if strings.Contains(query, ":2") {
			args = append(args, next.Format(time.DateOnly))
		}
		if err := db.QueryRowContext(ctx, query, args...).Scan(&count); err != nil || count != 0 {
			return nil, errors.New("save fixture requires no existing locks or group history")
		}
	}
	days := []int{5, 10, 15, next.AddDate(0, 0, -1).Day(), 20, 25}
	points := []int{1, 2, 3, 3, 3, 4}
	for i, day := range days {
		stamp := fixtureReportDate(month, day, i, cfg)
		group := Group{stamp.Format(dateTimeLayout), points[i], fmt.Sprint(91 + i)}
		err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM PGI.PI_DDD
   WHERE DATIZV = TO_DATE(:1,`+sqlDateTime+`) AND ID_S_TIPD = :2 AND ID1 = TO_NUMBER(:3)
   AND DATPRI = TO_DATE(:4,'YYYYMMDDHH24MISS')`, group.DatIzv, group.Point, group.ID1, cfg.RunID).Scan(&count)
		if err != nil || count != 1 {
			return nil, fmt.Errorf("save fixture group %d ownership check failed", i+1)
		}
		manifest.Groups = append(manifest.Groups, group)
	}
	for i, item := range fixtureItems(manifest.Groups) {
		group := item.Group
		var physicalID sql.NullString
		err := db.QueryRowContext(ctx, `SELECT COUNT(*), TO_CHAR(MIN(ID_PI_DD),'TM9') FROM PGI.PI_DD
   WHERE DATIZV = TO_DATE(:1,`+sqlDateTime+`) AND ID_S_TIPD = :2 AND ID1 = TO_NUMBER(:3)
   AND DATPRI = TO_DATE(:4,'YYYYMMDDHH24MISS') AND DECODE(VREPOC, TO_DATE(:5,`+sqlDateTime+`), 1, 0) = 1
   AND DECODE(ID2, TO_NUMBER(:6), 1, 0) = 1
   AND (ID_S_TIPD <> 3 OR (DECODE(VREZAV, TO_DATE(:7, `+sqlDateTime+`), 1, 0) = 1 AND TRAJ = :8))
   AND (ID_S_TIPD <> 4 OR (ID_S_VRPD = 12 AND ID_S_MRC = 6))`, group.DatIzv, group.Point, group.ID1, cfg.RunID, item.Start, item.DetailID, item.end, item.duration).Scan(&count, &physicalID)
		if err != nil || count != 1 || !physicalID.Valid {
			return nil, fmt.Errorf("save fixture item %d ownership check failed", i+1)
		}
		err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM PGI.PI_DD_HIST WHERE ID_PI_DD = TO_NUMBER(:1)", physicalID.String).Scan(&count)
		if err != nil || count != 0 {
			return nil, fmt.Errorf("save fixture item %d history preflight failed", i+1)
		}
		item.ID = physicalID.String
		manifest.Items = append(manifest.Items, item)
	}
	return manifest, nil
}
