package pdf

import (
	"bytes"
	"testing"

	"github.com/jung-kurt/gofpdf"
	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/models"
)

func TestDrawCorrectedDuration(t *testing.T) {
	for _, tc := range []struct{ commission, correction, label string }{
		{"VN", "00:00", "VN: 00:00"},
		{"DV", "99999:59", "DV: 99999:59"},
		{"VN", "", ""},
	} {
		t.Run(tc.commission+tc.correction, func(t *testing.T) {
			doc := gofpdf.New("P", "mm", "A4", "")
			doc.SetCompression(false)
			doc.AddPage()
			doc.SetFont("Helvetica", "", 7)
			x, y := doc.GetXY()
			drawCorrectedDuration(doc, models.DetailRow{TrajCommission: tc.commission, TrajCorrection: tc.correction})
			nextX, nextY := doc.GetXY()
			require.InDelta(t, x+14, nextX, 0.001)
			require.InDelta(t, y, nextY, 0.001)
			var output bytes.Buffer
			require.NoError(t, doc.Output(&output))
			if tc.label != "" {
				require.Contains(t, output.String(), tc.label)
			} else {
				require.NotContains(t, output.String(), "VN:")
			}
		})
	}
}

func TestMonthlyReportDurationFormatting(t *testing.T) {
	for _, tc := range []struct{ value, point, want string }{
		{"1:02:00", "2", "26:00"}, {"1:02:00", "3", "1:02"},
		{"0:01:30", "1", "01:30"}, {"29:57", "2", "29:57"},
		{"24:00", "1", "24:00"}, {"35:12", "3", "35:12"},
		{"1:24:00", "2", "1:24:00"}, {"1:02:60", "3", "1:02:60"},
		{"9999999999999999999:02:00", "2", "9999999999999999999:02:00"},
	} {
		require.Equal(t, tc.want, formatTrajanje(tc.value, tc.point))
	}
}
