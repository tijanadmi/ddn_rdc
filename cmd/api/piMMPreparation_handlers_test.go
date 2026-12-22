package api

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
	"github.com/tijanadmi/ddn_rdc/token"
	"github.com/tijanadmi/ddn_rdc/util"
)

type preparationTestStore struct {
	pgiAuthorizationStore
	read func(context.Context, int, int, int) (models.PreparationResult, error)
}

func (s preparationTestStore) GetPiMMPreparation(ctx context.Context, year, month, tipd int) (models.PreparationResult, error) {
	return s.read(ctx, year, month, tipd)
}

func TestPiMMPreparationRoutes(t *testing.T) {
	const route = "/mesecni/priprema"
	const parameters = "?month=3&year=2020&tipd=1"
	const commission = `{"id":42,"sifra":"2","naziv":"ZAM"}`

	zero, one, space, private := "0", "1", " ", "private-field"
	event := models.PreparationEvent{
		Key: models.PreparationEventKey{Datizv: "2020-03-02T12:34:56", Tipd: 1, ID1: "7"},
		RBR: 1, CommissionChoices: models.PreparationCommissionChoices{&one, &zero, nil, &space},
		Status: &private, DatPri: &private, DatIzm: &private,
		Items: []models.PreparationItem{
			{IDPiDD: "9999999999999999999", ID2: &zero, RedniBrojStavke: 1, IDPiPI: &private,
				IDSeq: &private, IDDogSmene: &private, IDStavke: &private, Status: &private, DatPri: &private,
				DatIzm: &private, TxRx: &private, Prenet: &private, PGIKor: &private,
				Original:              models.PreparationOriginal{Trajanje: &one},
				CommissionCorrections: map[string]models.PreparationCorrection{"3": {Napomena: &space}}},
			{IDPiDD: "9999999999999999998", RedniBrojStavke: 2},
		},
	}
	t4 := models.PreparationEvent{Key: models.PreparationEventKey{Datizv: "2020-03-02T12:34:56", Tipd: 4, ID1: "8"}, RBR: 1, MRC: &one, Opist4: &zero}
	wrappedUnavailable := errors.Join(errors.New("private error"), driver.ErrBadConn)

	for _, tc := range []struct {
		name, path                      string
		status                          int
		noToken, cancelRead             bool
		accountErr, profileErr, readErr error
		result                          models.PreparationResult
		args                            [3]int
	}{
		{name: "commission", path: route + "/komisije", status: 200},
		{name: "T1", path: route + parameters, status: 200, args: [3]int{2020, 3, 1}, result: models.PreparationResult{Events: []models.PreparationEvent{event}, TotalGroups: 1, TotalRows: 2}},
		{name: "T4", path: route + "?month=11&year=9999&tipd=4", status: 200, args: [3]int{9999, 11, 4}, result: models.PreparationResult{Events: []models.PreparationEvent{t4}, TotalGroups: 1}},
		{name: "empty", path: route + "?month=12&year=1&tipd=2", status: 200, args: [3]int{1, 12, 2}},
		{name: "T3", path: route + "?month=1&year=2020&tipd=3", status: 200, args: [3]int{2020, 1, 3}},
		{name: "missing", path: route + "?month=3&year=2020", status: 400},
		{name: "empty parameter", path: route + "?month=&year=2020&tipd=1", status: 400},
		{name: "duplicate", path: route + parameters + "&year=2020", status: 400},
		{name: "unknown", path: route + parameters + "&id_s_kom=8", status: 400},
		{name: "unknown replaces required", path: route + "?month=3&year=2020&user_id=99", status: 400},
		{name: "malformed query", path: route + parameters + "&%ZZ=x", status: 400},
		{name: "noninteger", path: route + "?month=3.5&year=2020&tipd=1", status: 400},
		{name: "month zero", path: route + "?month=0&year=2020&tipd=1", status: 400},
		{name: "month above range", path: route + "?month=13&year=2020&tipd=1", status: 400},
		{name: "year zero", path: route + "?month=3&year=0&tipd=1", status: 400},
		{name: "year above range", path: route + "?month=3&year=10000&tipd=1", status: 400},
		{name: "end outside range", path: route + "?month=12&year=9999&tipd=1", status: 400},
		{name: "point outside range", path: route + "?month=3&year=2020&tipd=5", status: 400},
		{name: "commission with query", path: route + "/komisije?id=9", status: 400},
		{name: "data requires token", path: route + parameters, status: 401, noToken: true},
		{name: "commission requires token", path: route + "/komisije", status: 401, noToken: true},
		{name: "inactive", path: route + parameters, status: 401, accountErr: repository.ErrInactiveUser},
		{name: "no profile", path: route + parameters, status: 403, profileErr: repository.ErrNoPGIMonthlyProfile},
		{name: "ambiguous", path: route + parameters, status: 409, profileErr: repository.ErrAmbiguousPGIMonthlyProfile},
		{name: "unavailable", path: route + parameters, status: 503, args: [3]int{2020, 3, 1}, readErr: wrappedUnavailable},
		{name: "canceled read", path: route + parameters, status: 200, args: [3]int{2020, 3, 1}, cancelRead: true, readErr: errors.New("private Oracle error")},
		{name: "internal", path: route + parameters, status: 500, args: [3]int{2020, 3, 1}, readErr: errors.New("private error"), result: models.PreparationResult{Events: []models.PreparationEvent{event}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reads := 0
			requestContext, cancel := context.WithCancel(context.Background())
			defer cancel()
			store := preparationTestStore{
				pgiAuthorizationStore: pgiAuthorizationStore{
					authStore: authStore{refresh: func(id int64) (*models.AuthUser, error) {
						require.NotEqual(t, 400, tc.status)
						require.Equal(t, int64(7), id)
						return &models.AuthUser{IDUser: id, Roles: []models.Role{{Code: "PGI"}}}, tc.accountErr
					}},
					lookup: func(id int64) (*models.PGIMonthlyAuthorization, error) {
						require.Equal(t, int64(7), id)
						return &models.PGIMonthlyAuthorization{IDUser: id, IDKor: 99, TISSifra: private, IDSKom: 42, SifraKom: "2", NazivKom: "ZAM"}, tc.profileErr
					},
				},
				read: func(ctx context.Context, year, month, tipd int) (models.PreparationResult, error) {
					reads++
					require.Same(t, requestContext, ctx)
					require.Equal(t, tc.args, [3]int{year, month, tipd})
					if tc.cancelRead {
						cancel()
					}
					return tc.result, tc.readErr
				},
			}
			server, err := NewServer(util.Config{TokenSymmetricKey: "test-key-for-preparation-http-routes"}, store)
			require.NoError(t, err)
			var cookie *http.Cookie
			if !tc.noToken {
				raw, _, err := server.tokenMaker.CreateToken(7, "test", nil, token.Access, time.Minute)
				require.NoError(t, err)
				cookie = &http.Cookie{Name: "access_token", Value: raw}
			}
			rec := authRequest(t, http.MethodGet, tc.path, "", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				req.Header.Set(preparationIdentityHeader, "7:99:42")
				server.router.ServeHTTP(w, req.WithContext(requestContext))
			}), cookie)
			require.Equal(t, tc.status, rec.Code, rec.Body.String())
			if tc.args == ([3]int{}) {
				require.Zero(t, reads)
			} else {
				require.Equal(t, 1, reads)
			}
			body := rec.Body.String()
			require.NotContains(t, body, "private error")
			require.NotContains(t, body, "private-field")
			if tc.status != 200 {
				require.NotContains(t, body, "dogadjaji")
				return
			}
			switch tc.name {
			case "canceled read":
				require.Empty(t, body)
			case "commission":
				require.JSONEq(t, `{"aktivniProfil":{"idUser":7,"idKor":99},"aktivnaKomisija":`+commission+`,"podrzaneTacke":[1,2,3,4],"identityBindingVersion":1}`, body)
			case "empty":
				require.JSONEq(t, `{"period":{"year":1,"month":12},"tipd":2,"aktivnaKomisija":`+commission+`,"totalGroups":0,"totalRows":0,"dogadjaji":[]}`, body)
			case "T4":
				require.JSONEq(t, `{"period":{"year":9999,"month":11},"tipd":4,"aktivnaKomisija":`+commission+`,"totalGroups":1,"totalRows":0,"dogadjaji":[{"kljuc":{"datizv":"2020-03-02T12:34:56","id_s_tipd":4,"id1":"8"},"rbr":1,"izboriKomisija":[null,null,null,null,null,null,null,null],"tekst":null,"mrc":"1","opist4":"0","stavke":[]}]}`, body)
			case "T1":
				for _, field := range []string{"pgi_kor", "id_pi_pi", "id_seq", "id_dog_smene", "id_stavke", "status", "datpri", "datizm", "tx_rx", "prenet", "STAV"} {
					require.NotContains(t, body, `"`+field+`":`)
				}
				var payload preparationResponse
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &payload))
				require.Equal(t, preparationCommissionResponse{ID: 42, Sifra: "2", Naziv: "ZAM"}, payload.ActiveCommission)
				require.Equal(t, 1, payload.TotalGroups)
				require.Equal(t, 2, payload.TotalRows)
				require.Len(t, payload.Events, 1)
				data := payload.Events[0]
				require.Equal(t, event.Key, data.Key)
				require.Equal(t, event.CommissionChoices, data.CommissionChoices)
				require.Len(t, data.Items, 2)
				require.Equal(t, "9999999999999999999", data.Items[0].IDPiDD)
				require.Equal(t, &zero, data.Items[0].ID2)
				require.Nil(t, data.Items[1].ID2)
				require.Equal(t, &one, data.Items[0].Original.Trajanje)
				require.Equal(t, &space, data.Items[0].CommissionCorrections["3"].Napomena)
			}
		})
	}
}
