package api

import (
	"context"
	"iter"
	"net/http"

	"github.com/code-visionary/d.universe-go/core"
)

// ClientsService provides access to Hub Client and Customer operations (3 operations).
type ClientsService struct {
	client *Client
}

// ListHubClientsParams filters GET /api/v1/hubs/{id}/clients (ListAdminHubClients).
type ListHubClientsParams struct {
	Limit           int
	Offset          int
	Query           string
	Began           []string
	LastOrderAfter  string
	LastOrderBefore string
	SortBy          string
	SortDirection   string
}

// ListHubCustomersParams filters GET /api/v1/hubs/{id}/customers (ListAdminHubCustomers).
type ListHubCustomersParams struct {
	Limit         int
	Offset        int
	Query         string
	SortBy        string
	SortDirection string
}

// List returns a page of hub clients (GET /api/v1/hubs/{id}/clients, ListAdminHubClients).
func (s *ClientsService) List(ctx context.Context, hubID string, params *ListHubClientsParams) (core.Page[AdminHubClient], error) {
	seg, err := pathSeg("hubID", hubID)
	if err != nil {
		return core.Page[AdminHubClient]{}, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetInt("limit", params.Limit).
			SetInt("offset", params.Offset).
			Set("query", params.Query).
			AddRepeated("began", params.Began).
			Set("last_order_after", params.LastOrderAfter).
			Set("last_order_before", params.LastOrderBefore).
			Set("sort_by", params.SortBy).
			Set("sort_direction", params.SortDirection)
	}
	return doPage[AdminHubClient](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/hubs/" + seg + "/clients",
		Query:  qb.Values(),
	})
}

// All returns a lazy Go 1.23 iterator over hub clients.
func (s *ClientsService) All(ctx context.Context, hubID string, params *ListHubClientsParams) iter.Seq2[AdminHubClient, error] {
	return iteratePages(ctx, params,
		func(p ListHubClientsParams) int { return p.Offset },
		func(p *ListHubClientsParams, off int) { p.Offset = off },
		func(ctx context.Context, p *ListHubClientsParams) (core.Page[AdminHubClient], error) {
			return s.List(ctx, hubID, p)
		},
	)
}

// Get fetches a single hub client (GET /api/v1/hubs/{id}/clients/{userId}, GetAdminHubClient).
func (s *ClientsService) Get(ctx context.Context, hubID, userID string) (*AdminHubClient, error) {
	hubSeg, err := pathSeg("hubID", hubID)
	if err != nil {
		return nil, err
	}
	userSeg, err := pathSeg("userID", userID)
	if err != nil {
		return nil, err
	}
	return doData[AdminHubClient](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/hubs/" + hubSeg + "/clients/" + userSeg,
	})
}

// ListCustomers returns a page of hub customers (GET /api/v1/hubs/{id}/customers, ListAdminHubCustomers).
func (s *ClientsService) ListCustomers(ctx context.Context, hubID string, params *ListHubCustomersParams) (core.Page[UserSummary], error) {
	seg, err := pathSeg("hubID", hubID)
	if err != nil {
		return core.Page[UserSummary]{}, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetInt("limit", params.Limit).
			SetInt("offset", params.Offset).
			Set("query", params.Query).
			Set("sort_by", params.SortBy).
			Set("sort_direction", params.SortDirection)
	}
	return doPage[UserSummary](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/hubs/" + seg + "/customers",
		Query:  qb.Values(),
	})
}

// AllCustomers returns a lazy Go 1.23 iterator over hub customers.
func (s *ClientsService) AllCustomers(ctx context.Context, hubID string, params *ListHubCustomersParams) iter.Seq2[UserSummary, error] {
	return iteratePages(ctx, params,
		func(p ListHubCustomersParams) int { return p.Offset },
		func(p *ListHubCustomersParams, off int) { p.Offset = off },
		func(ctx context.Context, p *ListHubCustomersParams) (core.Page[UserSummary], error) {
			return s.ListCustomers(ctx, hubID, p)
		},
	)
}
