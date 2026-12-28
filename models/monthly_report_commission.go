package models

import (
	"strconv"
	"strings"
)

// ResolveMonthlyReportValues preserves the original and the raw corrections.
func (r *PiMM) ResolveMonthlyReportValues(commission string) {
	r.EffectiveVrpd = monthlyReportOptional(r.Vrpd)
	r.EffectiveNazvrpd = monthlyReportOptional(r.Nazvrpd)
	r.EffectiveTraj = r.TrajRaw
	r.TrajCorrection = nil
	var id, name *string
	switch commission {
	case "2":
		id, name = r.IDSVrpdZAM, r.NazvrpdZAM
	case "3":
		id, name = r.IDSVrpdVNO, r.NazvrpdVNO
		r.TrajCorrection = r.TrajVNO
	case "4":
		id, name = r.IDSVrpdDV, r.NazvrpdDV
		r.TrajCorrection = r.TrajDV
	}
	if id != nil {
		r.EffectiveVrpd, r.EffectiveNazvrpd = id, name
	}
	if r.TrajCorrection != nil {
		r.EffectiveTraj = r.TrajCorrection
	}
}

func monthlyReportOptional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

type MonthlyReportDurationTotal struct {
	Unit          string `json:"unit"`
	PhysicalRows  int    `json:"physical_rows"`
	ValidRows     int    `json:"valid_rows"`
	NullRows      int    `json:"null_rows"`
	InvalidRows   int    `json:"invalid_rows"`
	KnownSubtotal *int64 `json:"known_subtotal"`
	CompleteTotal *int64 `json:"complete_total"`
	State         string `json:"total_state"`
}

// SumMonthlyReportDurations accepts the entire filtered result for one point.
func SumMonthlyReportDurations(rows []*PiMM, tipd int) *MonthlyReportDurationTotal {
	if tipd < 1 || tipd > 3 {
		return nil
	}
	total := &MonthlyReportDurationTotal{Unit: "MINUTES", State: "EMPTY"}
	if tipd == 3 {
		total.Unit = "HOURS"
	}
	var subtotal int64
	for _, row := range rows {
		total.PhysicalRows++
		if row.EffectiveTraj == nil {
			total.NullRows++
			continue
		}
		units, ok := monthlyReportDurationUnits(*row.EffectiveTraj, tipd)
		if !ok {
			total.InvalidRows++
			continue
		}
		total.ValidRows++
		subtotal += units
	}
	if total.ValidRows > 0 {
		total.KnownSubtotal = &subtotal
	}
	if total.PhysicalRows > 0 {
		total.State = "INCOMPLETE"
		if total.ValidRows == total.PhysicalRows {
			total.State = "COMPLETE"
			total.CompleteTotal = &subtotal
		}
	}
	return total
}

func monthlyReportDurationUnits(value string, tipd int) (int64, bool) {
	parts := strings.Split(value, ":")
	if len(value) > 8 || len(parts) != 2 || len(parts[0]) < 1 || len(parts[1]) != 2 {
		return 0, false
	}
	for _, part := range parts {
		for _, ch := range part {
			if ch < '0' || ch > '9' {
				return 0, false
			}
		}
	}
	major, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, false
	}
	minor, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, false
	}
	base := int64(60)
	if tipd == 3 {
		base = 24
	}
	if minor >= base {
		return 0, false
	}
	return major*base + minor, true
}
