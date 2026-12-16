package api

import (
	"context"
	"iter"
	"net/http"

	"github.com/code-visionary/d.universe-go/core"
)

// FulfillmentsService provides access to Fulfillment operations (14 operations).
type FulfillmentsService struct {
	client *Client
}

// ListFulfillmentsParams filters GET /api/v1/fulfillments and GET /api/v1/fulfillments/counts.
type ListFulfillmentsParams struct {
	Limit          int
	Offset         int
	Query          string
	SortBy         string
	SortDirection  string
	IDs            []string
	Kinds          []string
	HubIDs         []string
	OrganizationID string
	OrderIDs       []string
	CustomerIDs    []string
	AssigneeIDs    []string
	Statuses       []string
	DateFrom       string
	DateTo         string
	CreatedAfter   string
	CreatedBefore  string
}

// GetFulfillmentParams configures GET /api/v1/fulfillments/{id} (GetAdminFulfillment).
type GetFulfillmentParams struct {
	Include []string
}

// FindRescheduleSlotsParams filters GET /api/v1/fulfillments/{id}/slots (FindAdminRescheduleSlots).
type FindRescheduleSlotsParams struct {
	StartDate string
	EndDate   string
	Limit     int
	Offset    int
}

// FindBookingStartTimesParams filters GET /api/v1/fulfillments/{id}/start-times (FindAdminBookingStartTimes).
type FindBookingStartTimesParams struct {
	Date     string
	AgendaID string
}

// GetHubAgendaParams filters GET /api/v1/hubs/{hubId}/agenda (GetAdminHubAgenda).
type GetHubAgendaParams struct {
	Date string
}

func buildFulfillmentsQuery(params *ListFulfillmentsParams) *core.QueryBuilder {
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetInt("limit", params.Limit).
			SetInt("offset", params.Offset).
			Set("query", params.Query).
			Set("sort_by", params.SortBy).
			Set("sort_direction", params.SortDirection).
			AddRepeated("id", params.IDs).
			AddRepeated("kind", params.Kinds).
			AddRepeated("hub_id", params.HubIDs).
			Set("organization_id", params.OrganizationID).
			AddRepeated("order_id", params.OrderIDs).
			AddRepeated("customer_id", params.CustomerIDs).
			AddRepeated("assignee_id", params.AssigneeIDs).
			AddRepeated("status", params.Statuses).
			Set("date_from", params.DateFrom).
			Set("date_to", params.DateTo).
			Set("created_after", params.CreatedAfter).
			Set("created_before", params.CreatedBefore)
	}
	return qb
}

// List returns a single page of fulfillments (GET /api/v1/fulfillments, ListAdminFulfillments).
func (s *FulfillmentsService) List(ctx context.Context, params *ListFulfillmentsParams) (core.Page[AdminFulfillment], error) {
	return doPage[AdminFulfillment](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/fulfillments",
		Query:  buildFulfillmentsQuery(params).Values(),
	})
}

// All returns a lazy Go 1.23 iterator over fulfillments matching params.
func (s *FulfillmentsService) All(ctx context.Context, params *ListFulfillmentsParams) iter.Seq2[AdminFulfillment, error] {
	return iteratePages(ctx, params,
		func(p ListFulfillmentsParams) int { return p.Offset },
		func(p *ListFulfillmentsParams, off int) { p.Offset = off },
		s.List,
	)
}

// GetCurrentByAssignee fetches the delivery currently on the way for an assignee
// (GET /api/v1/fulfillments/assignees/{assigneeId}/current, GetCurrentAdminFulfillmentByAssignee).
func (s *FulfillmentsService) GetCurrentByAssignee(ctx context.Context, assigneeID string) (*AdminFulfillment, error) {
	seg, err := pathSeg("assigneeID", assigneeID)
	if err != nil {
		return nil, err
	}
	return doData[AdminFulfillment](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/fulfillments/assignees/" + seg + "/current",
	})
}

// CountByStatus counts fulfillments grouped by status
// (GET /api/v1/fulfillments/counts, CountAdminFulfillmentsByStatus).
func (s *FulfillmentsService) CountByStatus(ctx context.Context, params *ListFulfillmentsParams) (*AdminFulfillmentStatusCounts, error) {
	return doData[AdminFulfillmentStatusCounts](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/fulfillments/counts",
		Query:  buildFulfillmentsQuery(params).Values(),
	})
}

// Get fetches a fulfillment by ID (GET /api/v1/fulfillments/{id}, GetAdminFulfillment).
func (s *FulfillmentsService) Get(ctx context.Context, id string, params *GetFulfillmentParams) (*AdminFulfillment, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetCSV("include", params.Include)
	}
	return doData[AdminFulfillment](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/fulfillments/" + seg,
		Query:  qb.Values(),
	})
}

// Advance advances a delivery fulfillment to its next status
// (POST /api/v1/fulfillments/{id}/advance, AdvanceAdminFulfillment).
func (s *FulfillmentsService) Advance(ctx context.Context, id string, req AdvanceAdminFulfillmentRequest) (*AdminFulfillment, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminFulfillment](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/fulfillments/" + seg + "/advance",
		Body:   req,
	})
}

// MoveBooking moves a confirmed booking to another agenda
// (PATCH /api/v1/fulfillments/{id}/agenda, MoveAdminBooking).
func (s *FulfillmentsService) MoveBooking(ctx context.Context, id string, req MoveAdminBookingRequest) (*AdminFulfillment, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminFulfillment](ctx, s.client, core.Request{
		Method: http.MethodPatch,
		Path:   "/api/v1/fulfillments/" + seg + "/agenda",
		Body:   req,
	})
}

// Assign assigns delivery personnel to a fulfillment
// (PUT /api/v1/fulfillments/{id}/assignee, AssignAdminFulfillment).
func (s *FulfillmentsService) Assign(ctx context.Context, id string, req AssignAdminFulfillmentRequest) (*AdminFulfillment, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminFulfillment](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/fulfillments/" + seg + "/assignee",
		Body:   req,
	})
}

// SetEstimatedDelivery sets or updates the estimated arrival timestamp on an express delivery
// (PUT /api/v1/fulfillments/{id}/estimated-delivery, SetAdminFulfillmentEstimatedDelivery).
func (s *FulfillmentsService) SetEstimatedDelivery(ctx context.Context, id string, req SetAdminFulfillmentEstimatedDeliveryRequest) (*AdminFulfillment, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminFulfillment](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/fulfillments/" + seg + "/estimated-delivery",
		Body:   req,
	})
}

// RescheduleDelivery moves a confirmed delivery to a new slot
// (PATCH /api/v1/fulfillments/{id}/slot, RescheduleAdminDelivery).
func (s *FulfillmentsService) RescheduleDelivery(ctx context.Context, id string, req RescheduleAdminDeliveryRequest) (*AdminFulfillment, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminFulfillment](ctx, s.client, core.Request{
		Method: http.MethodPatch,
		Path:   "/api/v1/fulfillments/" + seg + "/slot",
		Body:   req,
	})
}

// FindRescheduleSlots lists eligible reschedule slots for a delivery
// (GET /api/v1/fulfillments/{id}/slots, FindAdminRescheduleSlots).
func (s *FulfillmentsService) FindRescheduleSlots(ctx context.Context, id string, params *FindRescheduleSlotsParams) (core.Page[AdminFulfillmentSlot], error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return core.Page[AdminFulfillmentSlot]{}, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("start_date", params.StartDate).
			Set("end_date", params.EndDate).
			SetInt("limit", params.Limit).
			SetInt("offset", params.Offset)
	}
	return doPage[AdminFulfillmentSlot](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/fulfillments/" + seg + "/slots",
		Query:  qb.Values(),
	})
}

// AllRescheduleSlots returns a lazy Go 1.23 iterator over reschedule slots for a delivery.
func (s *FulfillmentsService) AllRescheduleSlots(ctx context.Context, id string, params *FindRescheduleSlotsParams) iter.Seq2[AdminFulfillmentSlot, error] {
	return iteratePages(ctx, params,
		func(p FindRescheduleSlotsParams) int { return p.Offset },
		func(p *FindRescheduleSlotsParams, off int) { p.Offset = off },
		func(ctx context.Context, p *FindRescheduleSlotsParams) (core.Page[AdminFulfillmentSlot], error) {
			return s.FindRescheduleSlots(ctx, id, p)
		},
	)
}

// RescheduleBooking moves a confirmed booking to a new start time
// (PATCH /api/v1/fulfillments/{id}/start-time, RescheduleAdminBooking).
func (s *FulfillmentsService) RescheduleBooking(ctx context.Context, id string, req RescheduleAdminBookingRequest) (*AdminFulfillment, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminFulfillment](ctx, s.client, core.Request{
		Method: http.MethodPatch,
		Path:   "/api/v1/fulfillments/" + seg + "/start-time",
		Body:   req,
	})
}

// FindBookingStartTimes lists eligible reschedule start times for a booking
// (GET /api/v1/fulfillments/{id}/start-times, FindAdminBookingStartTimes).
func (s *FulfillmentsService) FindBookingStartTimes(ctx context.Context, id string, params *FindBookingStartTimesParams) ([]AdminBookingStartTime, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("date", params.Date).Set("agenda_id", params.AgendaID)
	}
	return doSlice[AdminBookingStartTime](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/fulfillments/" + seg + "/start-times",
		Query:  qb.Values(),
	})
}

// UpdateStatus updates a fulfillment status (PUT /api/v1/fulfillments/{id}/status, UpdateAdminFulfillmentStatus).
func (s *FulfillmentsService) UpdateStatus(ctx context.Context, id string, req AdminFulfillmentStatusUpdateRequest) (*AdminFulfillment, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminFulfillment](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/fulfillments/" + seg + "/status",
		Body:   req,
	})
}

// GetHubAgenda fetches the consolidated daily delivery and booking agenda for a hub
// (GET /api/v1/hubs/{hubId}/agenda, GetAdminHubAgenda).
func (s *FulfillmentsService) GetHubAgenda(ctx context.Context, hubID string, params *GetHubAgendaParams) (*AdminHubAgenda, error) {
	seg, err := pathSeg("hubID", hubID)
	if err != nil {
		return nil, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("date", params.Date)
	}
	return doData[AdminHubAgenda](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/hubs/" + seg + "/agenda",
		Query:  qb.Values(),
	})
}
