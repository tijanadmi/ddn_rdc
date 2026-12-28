package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/pdf"
)

type piMMReportPDFRequest struct {
	StartDate string `form:"start_date" binding:"required"`
	EndDate   string `form:"end_date" binding:"required"`
	Tipd      int    `form:"tipd" binding:"required,min=1,max=4"`
	Kom       string `form:"komisija" binding:"required"`
}

func (server *Server) getPiMMReportPDF(ctx *gin.Context) {
	var req piMMReportPDFRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "neispravni parametri izveštaja"})
		return
	}
	start, startErr := time.Parse("02.01.2006", req.StartDate)
	end, endErr := time.Parse("02.01.2006", req.EndDate)
	if startErr != nil || endErr != nil || end.Before(start) ||
		len(req.Kom) != 1 || req.Kom[0] < '0' || req.Kom[0] > '8' {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "neispravni parametri izveštaja"})
		return
	}

	arg := models.ListPiMMByParam{
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		Tipd:      req.Tipd,
		Kom:       req.Kom,
	}

	// 1️⃣ DB → grupisani report
	report, err := server.store.GetPiMMReportByParams(ctx, arg)
	if err != nil {
		if authorizationStoreUnavailable(err) {
			ctx.JSON(http.StatusServiceUnavailable, gin.H{"error": "izveštaj privremeno nije dostupan"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "neuspešno učitavanje izveštaja"})
		return
	}

	// 2️⃣ Report → PDF bytes
	pdfBytes, err := pdf.GeneratePiMMReportPDF(report)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "neuspešno generisanje izveštaja"})
		return
	}

	// 3️⃣ HEADERS
	ctx.Header("Content-Type", "application/pdf")
	ctx.Header("Content-Disposition", "inline; filename=pi_mm_report.pdf")
	ctx.Header("Content-Length", strconv.Itoa(len(pdfBytes)))

	ctx.Data(http.StatusOK, "application/pdf", pdfBytes)
}
