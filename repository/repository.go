package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/tijanadmi/ddn_rdc/models"
)

var (
	ErrInactiveUser               = errors.New("central user is inactive")
	ErrAmbiguousUser              = errors.New("central user is ambiguous")
	ErrNoPGIMonthlyProfile        = errors.New("PGI monthly profile not found")
	ErrAmbiguousPGIMonthlyProfile = errors.New("PGI monthly profile is ambiguous")
)

type DatabaseRepo interface {
	PreparationHistoryReader
	MonthlyHistoryReader
	Connection() *sql.DB
	//Authenticate(ctx context.Context, username, testPassword string) error
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
	GetAuthUserByID(ctx context.Context, idUser int64) (*models.AuthUser, error)
	GetUserByID(ctx context.Context, idUser int64) (*models.User, error)
	GetActiveTISSifre(ctx context.Context, idUser int64) ([]string, error)
	GetPGIMonthlyAuthorization(ctx context.Context, idUser int64) (*models.PGIMonthlyAuthorization, error)
	CreateSession(arg models.CreateSessionParams) (models.Session, error)
	GetSession(id uuid.UUID) (models.Session, error)

	DeleteDDNInterruptionOfDelivery(ctx context.Context, id int, version int) error
	GetDDNInterruptionOfDeliveryById(ctx context.Context, id int) (*models.DDNInterruptionOfDelivery, error)

	GetDDNInterruptionOfDeliveryByPage(ctx context.Context, arg models.ListInterruptionWithPaginationParams) ([]*models.DDNInterruptionOfDelivery, int, error)
	GetAllDDNInterruptionOfDelivery(ctx context.Context, arg models.ListInterruptionParams) ([]*models.DDNInterruptionOfDelivery, int, error)
	InsertDDNInterruptionOfDeliveryP(ctx context.Context, ddnintd models.CreateDDNInterruptionOfDeliveryPParams) (int, error)
	UpdateDDNInterruptionOfDeliveryP(ctx context.Context, id int, version int, ddnintd models.CreateDDNInterruptionOfDeliveryPParams) error
	UpdateDDNInterruptionOfDeliveryBI(ctx context.Context, id int, version int, bi int) error

	InsertDDNInterruptionOfDeliveryK(ctx context.Context, ddnintd models.CreateDDNInterruptionOfDeliveryKParams) (int, error)
	UpdateDDNInterruptionOfDeliveryK(ctx context.Context, id int, version int, ddnintd models.CreateDDNInterruptionOfDeliveryKParams) error

	GetMrcById(ctx context.Context, id int) (*models.SMrc, error)
	// GetSMrc(ctx context.Context, arg models.ListLimitOffsetParams) ([]*models.SMrc, error)
	GetSMrc(ctx context.Context) ([]*models.SMrc, error)
	GetSMrcForInsert(ctx context.Context) ([]*models.SMrc, error)

	GetOrgById(ctx context.Context, id int) (*models.SOrg, error)
	GetSOrg(ctx context.Context) ([]*models.SOrg, error)

	GetSTipPrekById(ctx context.Context, id int) (*models.STipPrek, error)
	// GetSTipPrek(ctx context.Context, arg models.ListLimitOffsetParams) ([]*models.STipPrek, error)
	GetSTipPrek(ctx context.Context) ([]*models.STipPrek, error)
	GetSVrPrekById(ctx context.Context, id int) (*models.SVrPrek, error)
	// GetSVrPrek(ctx context.Context, arg models.ListLimitOffsetParams) ([]*models.SVrPrek, error)
	GetSVrPrek(ctx context.Context) ([]*models.SVrPrek, error)
	GetSPodVrPrek(ctx context.Context) ([]*models.SPodVrPrek, error)
	GetSUzrokPrekById(ctx context.Context, id int) (*models.SUzrokPrek, error)
	// GetSUzrokPrek(ctx context.Context, arg models.ListLimitOffsetParams) ([]*models.SUzrokPrek, error)
	GetSUzrokPrek(ctx context.Context) ([]*models.SUzrokPrek, error)
	GetSPoduzrokPrekById(ctx context.Context, id int) (*models.SPoduzrokPrek, error)
	// GetSPoduzrokPrek(ctx context.Context, arg models.ListLimitOffsetParams) ([]*models.SPoduzrokPrek, error)
	GetSPoduzrokPrek(ctx context.Context, id_uzrok_prek int) ([]*models.SPoduzrokPrek, error)
	GetSMernaMestaById(ctx context.Context, id int) (*models.SMernaMesta, error)
	// GetSMernaMesta(ctx context.Context, arg models.ListLimitOffsetParams) ([]*models.SMernaMesta, error)
	GetSMernaMesta(ctx context.Context) ([]*models.SMernaMesta, error)
	GetObjById(ctx context.Context, id int) (*models.ObjLOV, error)
	GetObjTSRP(ctx context.Context, arg models.ListObjectParams) ([]*models.ObjLOV, error)
	// GetObjHETEVE(ctx context.Context, arg models.ListObjectLimitOffsetParams) ([]*models.ObjLOV, error)
	GetObjHETEVE(ctx context.Context, arg models.ListObjectParams) ([]*models.ObjLOV, error)
	GetPoljaGE(ctx context.Context, arg models.ListPoljaLimitOffsetParams) ([]*models.PoljaLOV, error)
	GetPoljeGEById(ctx context.Context, id int) (*models.PoljaLOV, error)

	SavePiMMPreparation(ctx context.Context, idUser int64, batch models.PreparationSaveBatch) (models.PreparationSaveResult, error)
	ListPiMMPreparationEventTypes(ctx context.Context, tipd int) ([]models.PreparationEventType, error)
	GetPiMMPreparationLock(ctx context.Context, period models.PreparationLockPeriod, profile models.PGIMonthlyAuthorization) (models.PreparationLockStatus, error)
	AcquirePiMMPreparationLock(ctx context.Context, period models.PreparationLockPeriod, profile models.PGIMonthlyAuthorization) (models.PreparationLockAcquisition, error)
	HeartbeatPiMMPreparationLock(ctx context.Context, period models.PreparationLockPeriod, profile models.PGIMonthlyAuthorization, token string) (models.PreparationLockStatus, error)
	ReleasePiMMPreparationLock(ctx context.Context, period models.PreparationLockPeriod, idUser int64, token string) error
	GetPiMMPreparation(ctx context.Context, year, month, tipd int) (models.PreparationResult, error)
	GetPiMMByParams(ctx context.Context, arg models.ListPiMMParams) ([]*models.PiMM, int, error)
	GetPiMMByParamsByPage(ctx context.Context, arg models.ListPiMMParamsByPage) ([]*models.PiMM, int, error)

	GetPiMMT4ByParams(ctx context.Context, arg models.ListPiMMT4Params) ([]*models.PiMMT4, int, error)
	GetPiMMT4ByParamsByPage(ctx context.Context, arg models.ListPiMMT4ParamsByPage) ([]*models.PiMMT4, int, error)

	GetPiDDByParams(ctx context.Context, arg models.ListPiDDParams) ([]*models.PiDD, int, error)
	GetPiDDByParamsByPage(ctx context.Context, arg models.ListPiDDParamsByPage) ([]*models.PiDD, int, error)
	GetPiDDT4ByParams(ctx context.Context, arg models.ListPiDDT4Params) ([]*models.PiMMT4, int, error)

	GetPiPIByParams(ctx context.Context, arg models.ListPiDDParams) ([]*models.PiDD, int, error)
	GetPiPIByParamsByPage(ctx context.Context, arg models.ListPiDDParamsByPage) ([]*models.PiDD, int, error)
	GetPiPIT4ByParams(ctx context.Context, arg models.ListPiDDT4Params) ([]*models.PiMMT4, int, error)

	GetPGDRadapuMes(ctx context.Context, arg models.ListPGD) ([]*models.PGDRadapuMes, error)
	GetPGDDapuA(ctx context.Context, arg models.ListPGD) ([]*models.PGDDapuA, error)

	GetPiMMReportByParams(ctx context.Context, arg models.ListPiMMByParam) (*models.Report, error)

	GetOtvoreneSmene(ctx context.Context) ([]models.Smena, error)
	GetSmenaByID(ctx context.Context, idSmene int) (*models.Smena, error)
	GetZatvoreneSmene(ctx context.Context, arg models.ListShiftsWithPaginationParams) ([]models.Smena, int, error)
	GetIskljucenjeById(ctx context.Context, id int) (*models.DogadjajDetaljno, error)
	GetObavBeleskaById(ctx context.Context, id int) (*models.DogadjajDetaljno, error)
	GetRadTSUById(ctx context.Context, id int) (*models.DogadjajDetaljno, error)
	GetRadTKById(ctx context.Context, id int) (*models.DogadjajDetaljno, error)
	GetRadSOPById(ctx context.Context, id int) (*models.DogadjajDetaljno, error)
	GetIspadById(ctx context.Context, id int) (*models.DogadjajDetaljno, error)
	GetPrekidPById(ctx context.Context, id int) (*models.DogadjajDetaljno, error)

	GetShemeByOrg(ctx context.Context, idOrg int, tipDok string) ([]models.Shema, error)
	GetShemaPutanjaByID(ctx context.Context, id int) (string, string, error)

	GetObavSlikeById(ctx context.Context, id int) ([]models.ObavSlika, error)

	GetAngazovaniRukovaociById(ctx context.Context, id int) (*models.DogadjajDetaljno, error)

	GetProizvodnjaPoSmeni(ctx context.Context, idSmene int, idTipSmene int) (string, error)
}
