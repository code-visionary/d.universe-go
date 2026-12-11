package api

import (
	"context"
	"iter"
	"net/http"

	"github.com/code-visionary/d.universe-go/core"
)

// OrdersService provides access to Order operations (6 operations).
type OrdersService struct {
	client *Client
}

// ListOrdersParams filters GET /api/v1/orders (ListAdminOrders).
type ListOrdersParams struct {
	Limit          int
	Offset         int
	Query          string
	SortBy         string
	SortDirection  string
	IDs            []string
	HubIDs         []string
	OrganizationID string
	CustomerIDs    []string
	PaymentIDs     []string
	CartIDs        []string
	Statuses       []string
	Acknowledged   *bool
	CreatedAfter   string
	CreatedBefore  string
	StartDate      string
	EndDate        string
}

// GetOrderParams configures GET /api/v1/orders/{id} (GetAdminOrder).
type GetOrderParams struct {
	Include []string
}

// SummarizeSalesRepCommissionsParams filters GET /api/v1/sales-rep-commissions/summary.
type SummarizeSalesRepCommissionsParams struct {
	SalesRepID     string
	HubID          string
	OrganizationID string
	From           string
	To             string
}

// List returns a single page of orders (GET /api/v1/orders, ListAdminOrders).
func (s *OrdersService) List(ctx context.Context, params *ListOrdersParams) (core.Page[AdminOrder], error) {
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetInt("limit", params.Limit).
			SetInt("offset", params.Offset).
			Set("query", params.Query).
			Set("sort_by", params.SortBy).
			Set("sort_direction", params.SortDirection).
			AddRepeated("id", params.IDs).
			AddRepeated("hub_id", params.HubIDs).
			Set("organization_id", params.OrganizationID).
			AddRepeated("customer_id", params.CustomerIDs).
			AddRepeated("payment_id", params.PaymentIDs).
			AddRepeated("cart_id", params.CartIDs).
			AddRepeated("status", params.Statuses).
			SetBoolPtr("acknowledged", params.Acknowledged).
			Set("created_after", params.CreatedAfter).
			Set("created_before", params.CreatedBefore).
			Set("start_date", params.StartDate).
			Set("end_date", params.EndDate)
	}
	return doPage[AdminOrder](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/orders",
		Query:  qb.Values(),
	})
}

// All returns a lazy Go 1.23 iterator over all orders matching params.
func (s *OrdersService) All(ctx context.Context, params *ListOrdersParams) iter.Seq2[AdminOrder, error] {
	return core.Iterate(ctx, func(ctx context.Context, offset int) (core.Page[AdminOrder], error) {
		p := ListOrdersParams{}
		if params != nil {
			p = *params
		}
		p.Offset = offset
		return s.List(ctx, &p)
	})
}

// Get fetches a single order by ID (GET /api/v1/orders/{id}, GetAdminOrder).
func (s *OrdersService) Get(ctx context.Context, id string, params *GetOrderParams) (*AdminOrder, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetCSV("include", params.Include)
	}
	return doData[AdminOrder](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/orders/" + seg,
		Query:  qb.Values(),
	})
}

// Acknowledge acknowledges a paid order (POST /api/v1/orders/{id}/acknowledgement, AcknowledgeAdminOrder).
func (s *OrdersService) Acknowledge(ctx context.Context, id string) (*AdminOrder, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminOrder](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/orders/" + seg + "/acknowledgement",
	})
}

// UpdatePicking marks a paid order line item picked/out_of_stock/pending
// (PUT /api/v1/orders/{id}/line-items/{line_item_id}/picking, UpdateAdminOrderPicking).
func (s *OrdersService) UpdatePicking(ctx context.Context, orderID, lineItemID string, req UpdateAdminOrderPickingRequest) (*AdminOrder, error) {
	orderSeg, err := pathSeg("orderID", orderID)
	if err != nil {
		return nil, err
	}
	itemSeg, err := pathSeg("lineItemID", lineItemID)
	if err != nil {
		return nil, err
	}
	return doData[AdminOrder](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/orders/" + orderSeg + "/line-items/" + itemSeg + "/picking",
		Body:   req,
	})
}

// UpdateStatus transitions an order status (PUT /api/v1/orders/{id}/status, UpdateAdminOrderStatus).
func (s *OrdersService) UpdateStatus(ctx context.Context, id string, req AdminOrderStatusUpdateRequest) (*AdminOrder, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminOrder](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/orders/" + seg + "/status",
		Body:   req,
	})
}

// SummarizeSalesRepCommissions summarizes sales rep commissions
// (GET /api/v1/sales-rep-commissions/summary, SummarizeAdminSalesRepCommissions).
func (s *OrdersService) SummarizeSalesRepCommissions(ctx context.Context, params *SummarizeSalesRepCommissionsParams) (*AdminSalesRepCommissionSummary, error) {
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("sales_rep_id", params.SalesRepID).
			Set("hub_id", params.HubID).
			Set("organization_id", params.OrganizationID).
			Set("from", params.From).
			Set("to", params.To)
	}
	return doData[AdminSalesRepCommissionSummary](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/sales-rep-commissions/summary",
		Query:  qb.Values(),
	})
}
