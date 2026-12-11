package api

import (
	"context"
	"net/http"

	"github.com/code-visionary/d.universe-go/core"
)

// SettingsService provides access to Hub Settings, Availability, Methods,
// Exceptions, Windows, and Work Area operations (17 operations).
type SettingsService struct {
	client *Client
}

// ListSettingsSubresourceParams filters hub settings exceptions, methods, and windows.
type ListSettingsSubresourceParams struct {
	HubID string
	Kind  string
}

// GetHubSettingsParams configures GET /api/v1/settings/{hubId} (GetAdminHubSettings).
type GetHubSettingsParams struct {
	Include []string
}

// ReplaceHubAvailabilityParams configures PUT /api/v1/settings/{hubId}/availability.
type ReplaceHubAvailabilityParams struct {
	Kind string
}

// ReplaceHubMethodsParams configures PUT /api/v1/settings/{hubId}/methods.
type ReplaceHubMethodsParams struct {
	Kind string
}

// DeleteWorkAreaParams configures DELETE /api/v1/settings/{hubId}/work-area.
type DeleteWorkAreaParams struct {
	Version *int64
}

// ListExceptions lists hub settings exceptions (GET /api/v1/settings/exceptions, ListAdminHubSettingsExceptions).
func (s *SettingsService) ListExceptions(ctx context.Context, params *ListSettingsSubresourceParams) (core.Page[AdminHubSettingsException], error) {
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("hub_id", params.HubID).Set("kind", params.Kind)
	}
	return doPage[AdminHubSettingsException](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/settings/exceptions",
		Query:  qb.Values(),
	})
}

// GetException fetches a hub settings exception by ID (GET /api/v1/settings/exceptions/{id}, GetAdminHubSettingsException).
func (s *SettingsService) GetException(ctx context.Context, id string) (*AdminHubSettingsException, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminHubSettingsException](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/settings/exceptions/" + seg,
	})
}

// UpdateException updates a hub settings exception (PUT /api/v1/settings/exceptions/{id}, UpdateAdminHubSettingsException).
func (s *SettingsService) UpdateException(ctx context.Context, id string, req AdminHubSettingsException) (*AdminHubSettingsException, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminHubSettingsException](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/settings/exceptions/" + seg,
		Body:   req,
	})
}

// ListMethods lists hub fulfillment method settings (GET /api/v1/settings/methods, ListAdminHubSettingsMethods).
func (s *SettingsService) ListMethods(ctx context.Context, params *ListSettingsSubresourceParams) (core.Page[AdminHubSettingsMethod], error) {
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("hub_id", params.HubID).Set("kind", params.Kind)
	}
	return doPage[AdminHubSettingsMethod](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/settings/methods",
		Query:  qb.Values(),
	})
}

// GetMethod fetches a hub fulfillment method setting (GET /api/v1/settings/methods/{id}, GetAdminHubSettingsMethod).
func (s *SettingsService) GetMethod(ctx context.Context, id string) (*AdminHubSettingsMethod, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminHubSettingsMethod](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/settings/methods/" + seg,
	})
}

// UpdateMethod updates a hub fulfillment method setting (PUT /api/v1/settings/methods/{id}, UpdateAdminHubSettingsMethod).
func (s *SettingsService) UpdateMethod(ctx context.Context, id string, req AdminHubSettingsMethod) (*AdminHubSettingsMethod, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminHubSettingsMethod](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/settings/methods/" + seg,
		Body:   req,
	})
}

// ListWindows lists hub availability windows (GET /api/v1/settings/windows, ListAdminHubSettingsWindows).
func (s *SettingsService) ListWindows(ctx context.Context, params *ListSettingsSubresourceParams) (core.Page[AdminHubSettingsWindow], error) {
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("hub_id", params.HubID).Set("kind", params.Kind)
	}
	return doPage[AdminHubSettingsWindow](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/settings/windows",
		Query:  qb.Values(),
	})
}

// GetWindow fetches a hub availability window (GET /api/v1/settings/windows/{id}, GetAdminHubSettingsWindow).
func (s *SettingsService) GetWindow(ctx context.Context, id string) (*AdminHubSettingsWindow, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminHubSettingsWindow](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/settings/windows/" + seg,
	})
}

// UpdateWindow updates a hub availability window (PUT /api/v1/settings/windows/{id}, UpdateAdminHubSettingsWindow).
func (s *SettingsService) UpdateWindow(ctx context.Context, id string, req AdminHubSettingsWindow) (*AdminHubSettingsWindow, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminHubSettingsWindow](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/settings/windows/" + seg,
		Body:   req,
	})
}

// Get fetches base hub settings (GET /api/v1/settings/{hubId}, GetAdminHubSettings).
func (s *SettingsService) Get(ctx context.Context, hubID string, params *GetHubSettingsParams) (*AdminHubSettings, error) {
	seg, err := pathSeg("hubID", hubID)
	if err != nil {
		return nil, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetCSV("include", params.Include)
	}
	return doData[AdminHubSettings](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/settings/" + seg,
		Query:  qb.Values(),
	})
}

// Update replaces base hub settings (PUT /api/v1/settings/{hubId}, UpdateAdminHubSettings).
func (s *SettingsService) Update(ctx context.Context, hubID string, req UpdateAdminHubSettingsRequest) (*AdminHubSettings, error) {
	seg, err := pathSeg("hubID", hubID)
	if err != nil {
		return nil, err
	}
	return doData[AdminHubSettings](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/settings/" + seg,
		Body:   req,
	})
}

// ReplaceAvailability replaces hub availability windows and exceptions
// (PUT /api/v1/settings/{hubId}/availability, ReplaceAdminHubAvailability).
func (s *SettingsService) ReplaceAvailability(ctx context.Context, hubID string, params *ReplaceHubAvailabilityParams, req ReplaceAdminHubAvailabilityRequest) (*AdminHubAvailability, error) {
	seg, err := pathSeg("hubID", hubID)
	if err != nil {
		return nil, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("kind", params.Kind)
	}
	return doData[AdminHubAvailability](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/settings/" + seg + "/availability",
		Query:  qb.Values(),
		Body:   req,
	})
}

// ReplaceFulfillmentMethods replaces hub fulfillment methods
// (PUT /api/v1/settings/{hubId}/methods, ReplaceAdminHubFulfillmentMethods).
func (s *SettingsService) ReplaceFulfillmentMethods(ctx context.Context, hubID string, params *ReplaceHubMethodsParams, req ReplaceAdminHubFulfillmentMethodsRequest) (*AdminHubFulfillmentMethods, error) {
	seg, err := pathSeg("hubID", hubID)
	if err != nil {
		return nil, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("kind", params.Kind)
	}
	return doData[AdminHubFulfillmentMethods](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/settings/" + seg + "/methods",
		Query:  qb.Values(),
		Body:   req,
	})
}

// GetWorkArea fetches a hub work area (GET /api/v1/settings/{hubId}/work-area, GetAdminHubWorkArea).
func (s *SettingsService) GetWorkArea(ctx context.Context, hubID string) (*AdminHubWorkArea, error) {
	seg, err := pathSeg("hubID", hubID)
	if err != nil {
		return nil, err
	}
	return doData[AdminHubWorkArea](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/settings/" + seg + "/work-area",
	})
}

// SaveWorkArea saves a hub work area (PUT /api/v1/settings/{hubId}/work-area, SaveAdminHubWorkArea).
func (s *SettingsService) SaveWorkArea(ctx context.Context, hubID string, req SaveAdminHubWorkAreaRequest) (*AdminHubWorkArea, error) {
	seg, err := pathSeg("hubID", hubID)
	if err != nil {
		return nil, err
	}
	return doData[AdminHubWorkArea](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/settings/" + seg + "/work-area",
		Body:   req,
	})
}

// DeleteWorkArea removes a hub work area (DELETE /api/v1/settings/{hubId}/work-area, DeleteAdminHubWorkArea).
func (s *SettingsService) DeleteWorkArea(ctx context.Context, hubID string, params *DeleteWorkAreaParams) (*AdminHubWorkArea, error) {
	seg, err := pathSeg("hubID", hubID)
	if err != nil {
		return nil, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetInt64Ptr("version", params.Version)
	}
	return doData[AdminHubWorkArea](ctx, s.client, core.Request{
		Method: http.MethodDelete,
		Path:   "/api/v1/settings/" + seg + "/work-area",
		Query:  qb.Values(),
	})
}

// ListWorkAreaCities lists city borders covering a hub work area
// (GET /api/v1/settings/{hubId}/work-area/cities, ListAdminHubWorkAreaCities).
func (s *SettingsService) ListWorkAreaCities(ctx context.Context, hubID string) ([]AdminWorkAreaCityBorder, error) {
	seg, err := pathSeg("hubID", hubID)
	if err != nil {
		return nil, err
	}
	return doSlice[AdminWorkAreaCityBorder](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/settings/" + seg + "/work-area/cities",
	})
}
