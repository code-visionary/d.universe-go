package api

import (
	"context"
	"iter"
	"net/http"

	"github.com/code-visionary/d.universe-go/core"
)

// FinanceService provides access to Hub Finance operations (3 operations).
type FinanceService struct {
	client *Client
}

// ListStatementParams filters GET /api/v1/hubs/{id}/finance/statement (ListAdminHubStatement).
type ListStatementParams struct {
	From   string
	To     string
	Limit  int
	Offset int
}

// ExportStatementCSVParams filters GET /api/v1/hubs/{id}/finance/statement.csv.
type ExportStatementCSVParams struct {
	From string
	To   string
}

// Get fetches hub financial summary (GET /api/v1/hubs/{id}/finance, GetAdminHubFinance).
func (s *FinanceService) Get(ctx context.Context, hubID string) (*AdminHubFinance, error) {
	seg, err := pathSeg("hubID", hubID)
	if err != nil {
		return nil, err
	}
	return doData[AdminHubFinance](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/hubs/" + seg + "/finance",
	})
}

// ListStatement lists hub financial statement lines
// (GET /api/v1/hubs/{id}/finance/statement, ListAdminHubStatement).
func (s *FinanceService) ListStatement(ctx context.Context, hubID string, params *ListStatementParams) (core.Page[AdminHubStatementLine], error) {
	seg, err := pathSeg("hubID", hubID)
	if err != nil {
		return core.Page[AdminHubStatementLine]{}, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("from", params.From).
			Set("to", params.To).
			SetInt("limit", params.Limit).
			SetInt("offset", params.Offset)
	}
	return doPage[AdminHubStatementLine](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/hubs/" + seg + "/finance/statement",
		Query:  qb.Values(),
	})
}

// AllStatement returns a lazy Go 1.23 iterator over hub financial statement lines.
func (s *FinanceService) AllStatement(ctx context.Context, hubID string, params *ListStatementParams) iter.Seq2[AdminHubStatementLine, error] {
	return iteratePages(ctx, params,
		func(p ListStatementParams) int { return p.Offset },
		func(p *ListStatementParams, off int) { p.Offset = off },
		func(ctx context.Context, p *ListStatementParams) (core.Page[AdminHubStatementLine], error) {
			return s.ListStatement(ctx, hubID, p)
		},
	)
}

// ExportStatementCSV downloads the hub financial statement as raw CSV bytes
// (pt-BR Excel dialect: UTF-8 BOM, ';' separator, CRLF)
// (GET /api/v1/hubs/{id}/finance/statement.csv, ExportAdminHubStatementCSV).
func (s *FinanceService) ExportStatementCSV(ctx context.Context, hubID string, params *ExportStatementCSVParams) ([]byte, error) {
	seg, err := pathSeg("hubID", hubID)
	if err != nil {
		return nil, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("from", params.From).
			Set("to", params.To)
	}
	resp, err := s.client.DoRaw(ctx, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/hubs/" + seg + "/finance/statement.csv",
		Query:  qb.Values(),
		Accept: "text/csv",
	})
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}
