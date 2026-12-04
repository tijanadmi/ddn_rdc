package models

// PGIMonthlyAuthorization is the server-resolved context for monthly preparation.
type PGIMonthlyAuthorization struct {
	IDUser   int64
	IDKor    int
	TISSifra string
	IDSKom   int
	SifraKom string
	NazivKom string
}
