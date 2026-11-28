package converter

import "github.com/hackim18/gotix/internal/model"

func ToSummaryReportResponse(totalPayments int, totalRevenue float64) *model.SummaryReportResponse {
	return &model.SummaryReportResponse{
		TotalTicketsSold: totalPayments,
		TotalRevenue:     totalRevenue,
	}
}
