package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

type preparationCommissionResponse struct {
	ID    int    `json:"id"`
	Sifra string `json:"sifra"`
	Naziv string `json:"naziv"`
}

type preparationPeriod struct {
	Year  int `json:"year"`
	Month int `json:"month"`
}

type preparationResponse struct {
	Period           preparationPeriod             `json:"period"`
	Tipd             int                           `json:"tipd"`
	ActiveCommission preparationCommissionResponse `json:"aktivnaKomisija"`
	TotalGroups      int                           `json:"totalGroups"`
	TotalRows        int                           `json:"totalRows"`
	Events           []preparationEventResponse    `json:"dogadjaji"`
}

type preparationEventResponse struct {
	Key               models.PreparationEventKey          `json:"kljuc"`
	RBR               int                                 `json:"rbr"`
	CommissionChoices models.PreparationCommissionChoices `json:"izboriKomisija"`
	Tekst             *string                             `json:"tekst"`
	MRC               *string                             `json:"mrc"`
	Opist4            *string                             `json:"opist4"`
	Items             []preparationItemResponse           `json:"stavke"`
}

type preparationItemResponse struct {
	IDPiDD                string                                  `json:"id_pi_dd"`
	ID2                   *string                                 `json:"id2"`
	RedniBrojStavke       int                                     `json:"redniBrojStavke"`
	Opis                  *string                                 `json:"opis"`
	Original              models.PreparationOriginal              `json:"original"`
	CommissionCorrections map[string]models.PreparationCorrection `json:"korekcijePoKomisiji"`
}

func preparationCommission(profile *models.PGIMonthlyAuthorization) preparationCommissionResponse {
	return preparationCommissionResponse{ID: profile.IDSKom, Sifra: profile.SifraKom, Naziv: profile.NazivKom}
}

func (server *Server) getPiMMPreparationCommissions(ctx *gin.Context) {
	if ctx.Request.URL.RawQuery != "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ovaj endpoint ne prihvata parametre"})
		return
	}
	profile, ok := server.authorizePGIMonthlyPreparation(ctx)
	if !ok {
		return
	}
	// Reject IDs that a JavaScript client could round to another identity.

	for _, id := range []int64{profile.IDUser, int64(profile.IDKor), int64(profile.IDSKom)} {
		if id <= 0 || id > repository.MaxPreparationIdentityID {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "neuspešna provera ovlašćenja"})
			return
		}
	}
	ctx.JSON(http.StatusOK, gin.H{
		"aktivniProfil":          gin.H{"idUser": profile.IDUser, "idKor": profile.IDKor},
		"aktivnaKomisija":        preparationCommission(profile),
		"podrzaneTacke":          [4]int{1, 2, 3, 4},
		"identityBindingVersion": 1,
	})
}

func preparationQueryInt(query url.Values, key string, maxValue int) int {
	values := query[key]
	if len(values) != 1 {
		return 0
	}
	value, err := strconv.Atoi(values[0])
	if err != nil || value < 1 || value > maxValue {
		return 0
	}
	return value
}

func stopCanceledPreparationRead(ctx *gin.Context) bool {
	if ctx.Request.Method != http.MethodGet || !errors.Is(ctx.Request.Context().Err(), context.Canceled) {
		return false
	}
	switch ctx.FullPath() {
	case "/mesecni/priprema", "/mesecni/priprema/komisije", "/mesecni/priprema/lock", "/mesecni/priprema/vrste-dogadjaja", preparationHistoryPath, preparationHistoryValuesPath, monthlyHistoryPath, monthlyHistoryValuesPath:
		ctx.Abort()
		return true
	default:
		return false
	}
}

func (server *Server) getPiMMPreparation(ctx *gin.Context) {
	query, err := url.ParseQuery(ctx.Request.URL.RawQuery)
	month := preparationQueryInt(query, "month", 12)
	year := preparationQueryInt(query, "year", 9999)
	tipd := preparationQueryInt(query, "tipd", 4)
	if err != nil || len(query) != 3 || month == 0 || year == 0 || tipd == 0 || (year == 9999 && month == 12) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "neispravni parametri mesečne pripreme"})
		return
	}

	profile, ok := server.authorizeBoundPreparation(ctx)
	if !ok {
		return
	}
	result, err := server.store.GetPiMMPreparation(ctx.Request.Context(), year, month, tipd)
	if stopCanceledPreparationRead(ctx) {
		return
	}
	if err != nil {
		if authorizationStoreUnavailable(err) {
			authInfrastructureError(ctx, "PGI monthly preparation read")
			return
		}
		log.Printf("PGI monthly preparation read failed: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "neuspešno čitanje mesečne pripreme"})
		return
	}

	response := preparationResponse{
		Period: preparationPeriod{Year: year, Month: month}, Tipd: tipd,
		ActiveCommission: preparationCommission(profile),
		TotalGroups:      result.TotalGroups, TotalRows: result.TotalRows,
		Events: make([]preparationEventResponse, 0, len(result.Events)),
	}
	for _, event := range result.Events {
		publicEvent := preparationEventResponse{
			Key: event.Key, RBR: event.RBR, CommissionChoices: event.CommissionChoices,
			Tekst: event.Tekst, MRC: event.MRC, Opist4: event.Opist4,
			Items: make([]preparationItemResponse, 0, len(event.Items)),
		}
		for _, item := range event.Items {
			publicEvent.Items = append(publicEvent.Items, preparationItemResponse{
				IDPiDD: item.IDPiDD, ID2: item.ID2, RedniBrojStavke: item.RedniBrojStavke,
				Opis: item.Opis, Original: item.Original, CommissionCorrections: item.CommissionCorrections,
			})
		}
		response.Events = append(response.Events, publicEvent)
	}
	ctx.JSON(http.StatusOK, response)
}
