package api

import (
	"context"
	"iter"
	"net/http"

	"github.com/code-visionary/d.universe-go/core"
)

// HubsService provides access to Hub operations (3 operations).
type HubsService struct {
	client *Client
}

// ListHubsParams filters GET /api/v1/hubs (ListAdminHubs).
type ListHubsParams struct {
	Limit           int
	Offset          int
	Query           string
	SortBy          string
	SortDirection   string
	IDs             []string
	CityIDs         []string
	OrganizationIDs []string
	Statuses        []string
	CreatedAfter    string
	CreatedBefore   string
}

// GetHubDashboardParams filters GET /api/v1/hubs/{id}/dashboard (GetAdminHubDashboard).
type GetHubDashboardParams struct {
	From string
	To   string
}

// List returns a single page of hubs (GET /api/v1/hubs, ListAdminHubs).
func (s *HubsService) List(ctx context.Context, params *ListHubsParams) (core.Page[AdminHub], error) {
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetInt("limit", params.Limit).
			SetInt("offset", params.Offset).
			Set("query", params.Query).
			Set("sort_by", params.SortBy).
			Set("sort_direction", params.SortDirection).
			AddRepeated("id", params.IDs).
			AddRepeated("city_id", params.CityIDs).
			AddRepeated("organization_id", params.OrganizationIDs).
			AddRepeated("status", params.Statuses).
			Set("created_after", params.CreatedAfter).
			Set("created_before", params.CreatedBefore)
	}
	return doPage[AdminHub](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/hubs",
		Query:  qb.Values(),
	})
}

// All returns a lazy Go 1.23 iterator over hubs matching params.
func (s *HubsService) All(ctx context.Context, params *ListHubsParams) iter.Seq2[AdminHub, error] {
	return core.Iterate(ctx, func(ctx context.Context, offset int) (core.Page[AdminHub], error) {
		p := ListHubsParams{}
		if params != nil {
			p = *params
		}
		p.Offset = offset
		return s.List(ctx, &p)
	})
}

// Get fetches a single hub by ID (GET /api/v1/hubs/{id}, GetAdminHub).
func (s *HubsService) Get(ctx context.Context, id string) (*AdminHub, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminHub](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/hubs/" + seg,
	})
}

// GetDashboard fetches hub dashboard metrics (GET /api/v1/hubs/{id}/dashboard, GetAdminHubDashboard).
func (s *HubsService) GetDashboard(ctx context.Context, id string, params *GetHubDashboardParams) (*AdminHubDashboard, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("from", params.From).Set("to", params.To)
	}
	return doData[AdminHubDashboard](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/hubs/" + seg + "/dashboard",
		Query:  qb.Values(),
	})
}
