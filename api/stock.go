package api

import (
	"context"
	"iter"
	"net/http"
	"strings"

	"github.com/code-visionary/d.universe-go/core"
)

// StockService provides access to Stock operations (6 operations).
// Stock mutation methods (Adjust, Receive, Reconcile) automatically enable safe
// retries (Idempotent: true) when IdempotencyKey is non-empty.
type StockService struct {
	client *Client
}

// ListLowStockParams filters GET /api/v1/hubs/{id}/low-stock (ListAdminHubLowStock).
type ListLowStockParams struct {
	Status string
	Limit  int
	Offset int
}

// ListStockMovementsParams filters GET /api/v1/units/{id}/stock/movements (ListAdminUnitStockMovements).
type ListStockMovementsParams struct {
	VariantID string
	Limit     int
	Offset    int
}

// ListLowStock lists variants at or below the hub low-stock threshold
// (GET /api/v1/hubs/{id}/low-stock, ListAdminHubLowStock).
func (s *StockService) ListLowStock(ctx context.Context, hubID string, params *ListLowStockParams) (core.Page[AdminLowStockVariant], error) {
	seg, err := pathSeg("hubID", hubID)
	if err != nil {
		return core.Page[AdminLowStockVariant]{}, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("status", params.Status).
			SetInt("limit", params.Limit).
			SetInt("offset", params.Offset)
	}
	return doPage[AdminLowStockVariant](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/hubs/" + seg + "/low-stock",
		Query:  qb.Values(),
	})
}

// AllLowStock returns a lazy Go 1.23 iterator over low-stock variants for a hub.
func (s *StockService) AllLowStock(ctx context.Context, hubID string, params *ListLowStockParams) iter.Seq2[AdminLowStockVariant, error] {
	return iteratePages(ctx, params,
		func(p ListLowStockParams) int { return p.Offset },
		func(p *ListLowStockParams, off int) { p.Offset = off },
		func(ctx context.Context, p *ListLowStockParams) (core.Page[AdminLowStockVariant], error) {
			return s.ListLowStock(ctx, hubID, p)
		},
	)
}

// ListUnitStock returns current stock balances for all tracked variants of a unit
// (GET /api/v1/units/{id}/stock, ListAdminUnitStock).
func (s *StockService) ListUnitStock(ctx context.Context, unitID string) ([]AdminStockBalance, error) {
	seg, err := pathSeg("unitID", unitID)
	if err != nil {
		return nil, err
	}
	return doSlice[AdminStockBalance](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/units/" + seg + "/stock",
	})
}

// ListMovements lists append-only stock movements for a unit
// (GET /api/v1/units/{id}/stock/movements, ListAdminUnitStockMovements).
func (s *StockService) ListMovements(ctx context.Context, unitID string, params *ListStockMovementsParams) (core.Page[AdminStockMovement], error) {
	seg, err := pathSeg("unitID", unitID)
	if err != nil {
		return core.Page[AdminStockMovement]{}, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("variant_id", params.VariantID).
			SetInt("limit", params.Limit).
			SetInt("offset", params.Offset)
	}
	return doPage[AdminStockMovement](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/units/" + seg + "/stock/movements",
		Query:  qb.Values(),
	})
}

// AllMovements returns a lazy Go 1.23 iterator over stock movements for a unit.
func (s *StockService) AllMovements(ctx context.Context, unitID string, params *ListStockMovementsParams) iter.Seq2[AdminStockMovement, error] {
	return iteratePages(ctx, params,
		func(p ListStockMovementsParams) int { return p.Offset },
		func(p *ListStockMovementsParams, off int) { p.Offset = off },
		func(ctx context.Context, p *ListStockMovementsParams) (core.Page[AdminStockMovement], error) {
			return s.ListMovements(ctx, unitID, p)
		},
	)
}

// Adjust applies a signed delta adjustment to variant stock
// (POST /api/v1/variants/{id}/stock/adjust, AdjustAdminVariantStock).
// Automatically marks the request idempotent when req.IdempotencyKey is non-empty.
func (s *StockService) Adjust(ctx context.Context, variantID string, req AdjustAdminVariantStockRequest) (*AdminStockBalance, error) {
	seg, err := pathSeg("variantID", variantID)
	if err != nil {
		return nil, err
	}
	return doData[AdminStockBalance](ctx, s.client, core.Request{
		Method:     http.MethodPost,
		Path:       "/api/v1/variants/" + seg + "/stock/adjust",
		Body:       req,
		Idempotent: strings.TrimSpace(req.IdempotencyKey) != "",
	})
}

// Receive records incoming inventory for a variant
// (POST /api/v1/variants/{id}/stock/receive, ReceiveAdminVariantStock).
// Automatically marks the request idempotent when req.IdempotencyKey is non-empty.
func (s *StockService) Receive(ctx context.Context, variantID string, req ReceiveAdminVariantStockRequest) (*AdminStockBalance, error) {
	seg, err := pathSeg("variantID", variantID)
	if err != nil {
		return nil, err
	}
	return doData[AdminStockBalance](ctx, s.client, core.Request{
		Method:     http.MethodPost,
		Path:       "/api/v1/variants/" + seg + "/stock/receive",
		Body:       req,
		Idempotent: strings.TrimSpace(req.IdempotencyKey) != "",
	})
}

// Reconcile sets variant stock on_hand to an authoritative physical count
// (POST /api/v1/variants/{id}/stock/reconcile, ReconcileAdminVariantStock).
// Automatically marks the request idempotent when req.IdempotencyKey is non-empty.
func (s *StockService) Reconcile(ctx context.Context, variantID string, req ReconcileAdminVariantStockRequest) (*AdminStockBalance, error) {
	seg, err := pathSeg("variantID", variantID)
	if err != nil {
		return nil, err
	}
	return doData[AdminStockBalance](ctx, s.client, core.Request{
		Method:     http.MethodPost,
		Path:       "/api/v1/variants/" + seg + "/stock/reconcile",
		Body:       req,
		Idempotent: strings.TrimSpace(req.IdempotencyKey) != "",
	})
}
