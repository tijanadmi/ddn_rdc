package pdf

import (
	"bytes"
	"testing"

	"github.com/jung-kurt/gofpdf"
	"github.com/stretchr/testify/require"
)

func TestDrawReportDuration(t *testing.T) {
	for _, duration := range []string{"00:00", "24:00", "99999:59", "1:02", ""} {
		t.Run(duration, func(t *testing.T) {
			doc := gofpdf.New("P", "mm", "A4", "")
			doc.SetCompression(false)
			doc.AddPage()
			doc.SetFont("Helvetica", "", 7)
			x, y := doc.GetXY()
			drawReportDuration(doc, duration)
			nextX, nextY := doc.GetXY()
			require.InDelta(t, x+14, nextX, 0.001)
			require.InDelta(t, y, nextY, 0.001)
			var output bytes.Buffer
			require.NoError(t, doc.Output(&output))
			if duration != "" {
				require.Contains(t, output.String(), duration)
			}
			require.NotContains(t, output.String(), "VN:")
			require.NotContains(t, output.String(), "DV:")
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
