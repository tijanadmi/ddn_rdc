package models

import "testing"

func TestMonthlyReportValuesAndTotals(t *testing.T) {
	raw, zero, dv, id, name := "29:57", "00:00", "24:00", "22", "DV"
	for _, code := range []string{"0", "1", "2", "3", "4", "5", "6", "7", "8"} {
		r := &PiMM{Vrpd: "12", Nazvrpd: "Original", TrajRaw: &raw, TrajDV: &dv, TrajVNO: &zero, IDSVrpdDV: &id, NazvrpdDV: &name, IDSVrpdZAM: &id}
		r.ResolveMonthlyReportValues(code)
		want := raw
		if code == "3" {
			want = zero
		}
		if code == "4" {
			want = dv
		}
		if *r.EffectiveTraj != want || *r.TrajRaw != raw {
			t.Fatalf("commission %s duration", code)
		}
		if code == "2" && (*r.EffectiveVrpd != id || r.EffectiveNazvrpd != nil) {
			t.Fatal("unknown corrected name")
		}
		if code == "4" && *r.EffectiveNazvrpd != name {
			t.Fatal("DV name")
		}
	}
	bad := " 1:02"
	rows := []*PiMM{{EffectiveTraj: &zero}, {EffectiveTraj: &raw}, {}, {EffectiveTraj: &bad}}
	total := SumMonthlyReportDurations(rows, 2)
	if total.State != "INCOMPLETE" || total.PhysicalRows != 4 || total.NullRows != 1 || total.InvalidRows != 1 || *total.KnownSubtotal != 1797 || total.CompleteTotal != nil {
		t.Fatalf("unexpected total: %+v", total)
	}
	total = SumMonthlyReportDurations(rows[:1], 2)
	if total.State != "COMPLETE" || *total.CompleteTotal != 0 {
		t.Fatal("zero total")
	}
	total = SumMonthlyReportDurations(nil, 3)
	if total.State != "EMPTY" || total.CompleteTotal != nil || total.KnownSubtotal != nil {
		t.Fatal("empty total")
	}
	if SumMonthlyReportDurations(rows, 4) != nil {
		t.Fatal("T4")
	}
	day := "35:12"
	total = SumMonthlyReportDurations([]*PiMM{{EffectiveTraj: &day}}, 3)
	if *total.CompleteTotal != 852 || total.Unit != "HOURS" {
		t.Fatal("T3 units")
	}
}

func TestMonthlyReportAllCommissionsUsesOriginalValues(t *testing.T) {
	raw, zero, zamID, dvID, vnID := "29:57", "00:00", "21", "22", "23"
	zam, dv, vn := "ZAM", "DV", "VN"
	row := &PiMM{Vrpd: "12", Nazvrpd: "Original", TrajRaw: &raw,
		IDSVrpdZAM: &zamID, NazvrpdZAM: &zam, IDSVrpdDV: &dvID, NazvrpdDV: &dv,
		IDSVrpdVNO: &vnID, NazvrpdVNO: &vn, TrajDV: &zero, TrajVNO: &zero}
	row.ResolveMonthlyReportValues("4")
	row.ResolveMonthlyReportValues("0")
	if *row.EffectiveVrpd != "12" || *row.EffectiveNazvrpd != "Original" || *row.EffectiveTraj != raw || row.TrajCorrection != nil {
		t.Fatal("all-commission report did not retain the original values")
	}
	total := SumMonthlyReportDurations([]*PiMM{row}, 2)
	if total.PhysicalRows != 1 || total.State != "COMPLETE" || *total.CompleteTotal != 1797 {
		t.Fatal("all-commission duration did not use the original physical row")
	}
}
