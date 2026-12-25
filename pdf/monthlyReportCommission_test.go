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
