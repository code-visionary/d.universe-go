package api

import (
	"context"
	"iter"
	"net/http"

	"github.com/code-visionary/d.universe-go/core"
)

// AgendasService provides access to Agenda and Attendant Commission operations (5 operations).
type AgendasService struct {
	client *Client
}

// ListHubAgendasParams filters GET /api/v1/hubs/{hubId}/agendas (ListAdminHubAgendas).
type ListHubAgendasParams struct {
	Statuses []string
	Limit    int
	Offset   int
}

// SummarizeAttendantCommissionsParams filters GET /api/v1/attendant-commissions/summary.
type SummarizeAttendantCommissionsParams struct {
	AssigneeID string
	AgendaID   string
	HubID      string
	From       string
	To         string
}

// Get fetches an agenda by ID (GET /api/v1/agendas/{id}, GetAdminAgenda).
func (s *AgendasService) Get(ctx context.Context, id string) (*AdminAgenda, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminAgenda](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/agendas/" + seg,
	})
}

// Update updates an agenda (PUT /api/v1/agendas/{id}, UpdateAdminAgenda).
func (s *AgendasService) Update(ctx context.Context, id string, req UpdateAdminAgendaRequest) (*AdminAgenda, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminAgenda](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/agendas/" + seg,
		Body:   req,
	})
}

// ReplaceAvailability replaces an agenda's availability hours
// (PUT /api/v1/agendas/{id}/availability, ReplaceAdminAgendaAvailability).
func (s *AgendasService) ReplaceAvailability(ctx context.Context, id string, req ReplaceAdminAgendaHoursRequest) (*AdminAgenda, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminAgenda](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/agendas/" + seg + "/availability",
		Body:   req,
	})
}

// ListForHub lists agendas belonging to a hub
// (GET /api/v1/hubs/{hubId}/agendas, ListAdminHubAgendas).
func (s *AgendasService) ListForHub(ctx context.Context, hubID string, params *ListHubAgendasParams) (core.Page[AdminAgenda], error) {
	seg, err := pathSeg("hubID", hubID)
	if err != nil {
		return core.Page[AdminAgenda]{}, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetCSV("status", params.Statuses).
			SetInt("limit", params.Limit).
			SetInt("offset", params.Offset)
	}
	return doPage[AdminAgenda](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/hubs/" + seg + "/agendas",
		Query:  qb.Values(),
	})
}

// AllForHub returns a lazy Go 1.23 iterator over agendas belonging to a hub.
func (s *AgendasService) AllForHub(ctx context.Context, hubID string, params *ListHubAgendasParams) iter.Seq2[AdminAgenda, error] {
	return iteratePages(ctx, params,
		func(p ListHubAgendasParams) int { return p.Offset },
		func(p *ListHubAgendasParams, off int) { p.Offset = off },
		func(ctx context.Context, p *ListHubAgendasParams) (core.Page[AdminAgenda], error) {
			return s.ListForHub(ctx, hubID, p)
		},
	)
}

// SummarizeAttendantCommissions summarizes attendant commissions
// (GET /api/v1/attendant-commissions/summary, SummarizeAdminAttendantCommissions).
func (s *AgendasService) SummarizeAttendantCommissions(ctx context.Context, params *SummarizeAttendantCommissionsParams) (*AdminAttendantCommissionSummary, error) {
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("assignee_id", params.AssigneeID).
			Set("agenda_id", params.AgendaID).
			Set("hub_id", params.HubID).
			Set("from", params.From).
			Set("to", params.To)
	}
	return doData[AdminAttendantCommissionSummary](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/attendant-commissions/summary",
		Query:  qb.Values(),
	})
}
