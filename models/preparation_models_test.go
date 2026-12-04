package models

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPreparationJSONPreservesNullableValues(t *testing.T) {
	zero, one, space := "0", "1", " "
	upstreamID := "9223372036854775809"
	data, err := json.Marshal(PreparationEvent{
		CommissionChoices: PreparationCommissionChoices{&one, &zero, nil, &space},
		Items: []PreparationItem{
			{IDPiDD: "9999999999999999999", IDPiPI: &upstreamID, ID2: &zero, RedniBrojStavke: 1},
			{IDPiDD: "9999999999999999998", RedniBrojStavke: 2},
		},
	})
	require.NoError(t, err)

	var result struct {
		Choices []json.RawMessage `json:"izboriKomisija"`
		Items   []struct {
			IDPiDD          string          `json:"id_pi_dd"`
			IDPiPI          json.RawMessage `json:"id_pi_pi"`
			ID2             json.RawMessage `json:"id2"`
			RedniBrojStavke int             `json:"redniBrojStavke"`
		} `json:"stavke"`
	}
	require.NoError(t, json.Unmarshal(data, &result))
	require.Len(t, result.Choices, 8)
	for i, want := range []string{`"1"`, `"0"`, `null`, `" "`, `null`, `null`, `null`, `null`} {
		require.JSONEq(t, want, string(result.Choices[i]))
	}
	require.Len(t, result.Items, 2)
	require.Equal(t, "9999999999999999999", result.Items[0].IDPiDD)
	require.JSONEq(t, `"9223372036854775809"`, string(result.Items[0].IDPiPI))
	require.JSONEq(t, `"0"`, string(result.Items[0].ID2))
	require.JSONEq(t, `null`, string(result.Items[1].ID2))
	require.Equal(t, 2, result.Items[1].RedniBrojStavke)
}
