package models

// PreparationEventKey preserves the full Oracle DATE and original event ID.
type PreparationEventKey struct {
	Datizv string `json:"datizv"`
	Tipd   int    `json:"id_s_tipd"`
	ID1    string `json:"id1"`
}

// PreparationCommissionChoices carries KOM1 through KOM8 in that order.
// A nil value represents Oracle NULL. Spaces and stored codes are preserved.
type PreparationCommissionChoices [8]*string

type PreparationEvent struct {
	Status *string `json:"status"`
	DatPri *string `json:"datpri"`
	DatIzm *string `json:"datizm"`

	Key               PreparationEventKey          `json:"kljuc"`
	RBR               int                          `json:"rbr"`
	CommissionChoices PreparationCommissionChoices `json:"izboriKomisija"`
	Tekst             *string                      `json:"tekst"`
	MRC               *string                      `json:"mrc"`
	Opist4            *string                      `json:"opist4"`
	Items             []PreparationItem            `json:"stavke"`
}

type PreparationItem struct {
	IDSeq      *string `json:"id_seq"`
	IDDogSmene *string `json:"id_dog_smene"`
	IDStavke   *string `json:"id_stavke"`
	Status     *string `json:"status"`
	TxRx       *string `json:"tx_rx"`
	Prenet     *string `json:"prenet"`
	PGIKor     *string `json:"pgi_kor"`
	DatPri     *string `json:"datpri"`
	DatIzm     *string `json:"datizm"`

	IDPiDD                string                           `json:"id_pi_dd"`
	IDPiPI                *string                          `json:"id_pi_pi"`
	ID2                   *string                          `json:"id2"`
	RedniBrojStavke       int                              `json:"redniBrojStavke"`
	Opis                  *string                          `json:"opis"`
	Original              PreparationOriginal              `json:"original"`
	CommissionCorrections map[string]PreparationCorrection `json:"korekcijePoKomisiji"`
}

type PreparationOriginal struct {
	IDTipOb    *string `json:"id_tipob"`
	TrafoID    *string `json:"trafo_id"`
	TrafoNaz   *string `json:"trafo_naz"`
	PrenOdn    *string `json:"pren_odn"`
	ID2TipOb   *string `json:"id2_tipob"`
	ObID2      *string `json:"ob_id2"`
	IDSNap     *string `json:"id_s_nap"`
	P2TrafID   *string `json:"p2_traf_id"`
	Funkc      *string `json:"funkc"`
	SkrVrpd    *string `json:"skr_vrpd"`
	IDSVremUsl *string `json:"id_s_vrem_usl"`
	ID1SGruZr  *string `json:"id1_s_gruzr"`
	ID1SUzrok  *string `json:"id1_s_uzrok"`
	ID2SGruZr  *string `json:"id2_s_gruzr"`
	ID2SUzrok  *string `json:"id2_s_uzrok"`
	IDSVrOpr   *string `json:"id_s_vropr"`
	IDSGrRaz   *string `json:"id_s_grraz"`
	IDSRazlog  *string `json:"id_s_razlog"`

	IDSMrc     *string `json:"id_s_mrc"`
	ObID       *string `json:"ob_id"`
	ObSif      *string `json:"ob_sif"`
	NazOb      *string `json:"nazob"`
	ObSifNaz   *string `json:"ob_sif_naz"`
	TipOb      *string `json:"tipob"`
	Polje      *string `json:"polje"`
	ImePo      *string `json:"ime_po"`
	PoljeTrafo *string `json:"polje_trafo"`
	Napon      *string `json:"napon"`
	FUP        *string `json:"fup"`
	PocPP      *string `json:"poc_pp"`
	ZavPP      *string `json:"zav_pp"`
	Traj1      *string `json:"traj1"`
	IDSVrpd    *string `json:"id_s_vrpd"`
	NazVrpd    *string `json:"nazvrpd"`
	VremUsl    *string `json:"vrem_usl"`
	GruZr1     *string `json:"gruzr1"`
	Uzrok1     *string `json:"uzrok1"`
	GruZr2     *string `json:"gruzr2"`
	Uzrok2     *string `json:"uzrok2"`
	Snaga      *string `json:"snaga"`
	VrOpr      *string `json:"vropr"`
	GrRaz      *string `json:"grraz"`
	Razlog     *string `json:"razlog"`
	Vrepoc     *string `json:"vrepoc"`
	Vrezav     *string `json:"vrezav"`
	Trajanje   *string `json:"trajanje"`
}

type PreparationCorrection struct {
	NazVrpd  *string `json:"nazvrpd"`
	Napomena *string `json:"napomena"`
	IDSVrpd  *string `json:"id_s_vrpd"`
	Trajanje *string `json:"trajanje"`
}

type PreparationResult struct {
	Events      []PreparationEvent `json:"dogadjaji"`
	TotalGroups int                `json:"totalGroups"`
	TotalRows   int                `json:"totalRows"`
}
