package pdf

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/jung-kurt/gofpdf"
)

func fitText(pdf *gofpdf.Fpdf, txt string, maxWidth float64) string {
	if txt == "" {
		return ""
	}

	if pdf.GetStringWidth(txt) <= maxWidth {
		return txt
	}

	runes := []rune(txt)
	for len(runes) > 0 {
		runes = runes[:len(runes)-1]
		candidate := string(runes) + "…"
		if pdf.GetStringWidth(candidate) <= maxWidth {
			return candidate
		}
	}
	return ""
}

func formatTrajanje(traj string, tipd string) string {
	parts := strings.Split(traj, ":")
	if len(parts) != 3 || (tipd != "1" && tipd != "2" && tipd != "3") {
		return traj
	}
	if tipd == "1" {
		return parts[1] + ":" + parts[2]
	}
	for _, part := range parts {
		if part == "" {
			return traj
		}
		for _, ch := range part {
			if ch < '0' || ch > '9' {
				return traj
			}
		}
	}
	days, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return traj
	}
	hours, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || hours > 23 {
		return traj
	}
	minutes, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || minutes > 59 {
		return traj
	}
	if tipd == "3" {
		return parts[0] + ":" + parts[1]
	}
	if days > (math.MaxInt64-hours)/24 {
		return traj
	}
	return fmt.Sprintf("%02d:%02d", days*24+hours, minutes)
}

func resetX(pdf *gofpdf.Fpdf) {
	left, _, _, _ := pdf.GetMargins()
	pdf.SetX(left)
}

func withLayout(pdf *gofpdf.Fpdf, fn func()) {
	x, y := pdf.GetXY()
	fn()
	pdf.SetXY(x, y)
}
