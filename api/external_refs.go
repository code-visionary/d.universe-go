package api

import (
	"context"
	"iter"
	"net/http"

	"github.com/code-visionary/d.universe-go/core"
)

// ExternalRefsService manages External reference mappings for the current integration (4 operations).
type ExternalRefsService struct {
	client *Client
}

// ListExternalRefsParams filters GET /api/v1/integrations/current/external-refs.
type ListExternalRefsParams struct {
	Limit         int
	Offset        int
	Query         string
	SortBy        string
	SortDirection string
	EntityTypes   []string
}

// List returns a single page of external references
// (GET /api/v1/integrations/current/external-refs, ListCurrentIntegrationExternalRefs).
func (s *ExternalRefsService) List(ctx context.Context, params *ListExternalRefsParams) (core.Page[AdminIntegrationExternalRef], error) {
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetInt("limit", params.Limit).
			SetInt("offset", params.Offset).
			Set("query", params.Query).
			Set("sort_by", params.SortBy).
			Set("sort_direction", params.SortDirection).
			AddRepeated("entity_type", params.EntityTypes)
	}
	return doPage[AdminIntegrationExternalRef](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/integrations/current/external-refs",
		Query:  qb.Values(),
	})
}

// All returns a lazy Go 1.23 iterator over all external references matching params.
func (s *ExternalRefsService) All(ctx context.Context, params *ListExternalRefsParams) iter.Seq2[AdminIntegrationExternalRef, error] {
	return core.Iterate(ctx, func(ctx context.Context, offset int) (core.Page[AdminIntegrationExternalRef], error) {
		p := ListExternalRefsParams{}
		if params != nil {
			p = *params
		}
		p.Offset = offset
		return s.List(ctx, &p)
	})
}

// UpsertBatch atomically upserts external reference mappings
// (PUT /api/v1/integrations/current/external-refs, UpsertCurrentIntegrationExternalRefs).
func (s *ExternalRefsService) UpsertBatch(ctx context.Context, req UpsertIntegrationExternalRefsRequest) ([]AdminIntegrationExternalRef, error) {
	return doSlice[AdminIntegrationExternalRef](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/integrations/current/external-refs",
		Body:   req,
	})
}

// Lookup resolves a batch of external IDs or d.App IDs to external reference records
// (POST /api/v1/integrations/current/external-refs/lookup, LookupCurrentIntegrationExternalRefs).
func (s *ExternalRefsService) Lookup(ctx context.Context, req LookupIntegrationExternalRefsRequest) ([]AdminIntegrationExternalRef, error) {
	return doSlice[AdminIntegrationExternalRef](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/integrations/current/external-refs/lookup",
		Body:   req,
	})
}

// Delete removes an external reference mapping
// (DELETE /api/v1/integrations/current/external-refs/{entityType}/{externalId}, DeleteCurrentIntegrationExternalRef).
func (s *ExternalRefsService) Delete(ctx context.Context, entityType, externalID string) error {
	etSeg, err := pathSeg("entityType", entityType)
	if err != nil {
		return err
	}
	extSeg, err := pathSeg("externalID", externalID)
	if err != nil {
		return err
	}
	return doEmpty(ctx, s.client, core.Request{
		Method: http.MethodDelete,
		Path:   "/api/v1/integrations/current/external-refs/" + etSeg + "/" + extSeg,
	})
}
