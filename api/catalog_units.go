package api

import (
	"context"
	"iter"
	"net/http"

	"github.com/code-visionary/d.universe-go/core"
)

// --- OrgUnits (14 operations) ---

// OrgUnitsService provides access to Organization Catalog Unit operations (14 operations).
type OrgUnitsService struct {
	client *Client
}

// ListOrgUnitsParams filters GET /api/v1/organizations/{orgId}/units (ListAdminOrgUnits).
type ListOrgUnitsParams struct {
	Limit         int
	Offset        int
	Query         string
	SortBy        string
	SortDirection string
	Kinds         []string
	Statuses      []string
}

// PublishToHub publishes multiple org units to a hub
// (POST /api/v1/organizations/{orgId}/hubs/{hubId}/publish-units, PublishAdminOrgUnitsToHub).
func (s *OrgUnitsService) PublishToHub(ctx context.Context, orgID, hubID string, req PublishAdminOrgUnitsToHubRequest) ([]AdminOrgUnitHubPublishOutcome, error) {
	orgSeg, err := pathSeg("orgID", orgID)
	if err != nil {
		return nil, err
	}
	hubSeg, err := pathSeg("hubID", hubID)
	if err != nil {
		return nil, err
	}
	return doSlice[AdminOrgUnitHubPublishOutcome](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/organizations/" + orgSeg + "/hubs/" + hubSeg + "/publish-units",
		Body:   req,
	})
}

// List returns a page of organization units
// (GET /api/v1/organizations/{orgId}/units, ListAdminOrgUnits).
func (s *OrgUnitsService) List(ctx context.Context, orgID string, params *ListOrgUnitsParams) (core.Page[AdminOrgUnit], error) {
	orgSeg, err := pathSeg("orgID", orgID)
	if err != nil {
		return core.Page[AdminOrgUnit]{}, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetInt("limit", params.Limit).
			SetInt("offset", params.Offset).
			Set("query", params.Query).
			Set("sort_by", params.SortBy).
			Set("sort_direction", params.SortDirection).
			AddRepeated("kind", params.Kinds).
			AddRepeated("status", params.Statuses)
	}
	return doPage[AdminOrgUnit](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/organizations/" + orgSeg + "/units",
		Query:  qb.Values(),
	})
}

// All returns a lazy Go 1.23 iterator over organization units.
func (s *OrgUnitsService) All(ctx context.Context, orgID string, params *ListOrgUnitsParams) iter.Seq2[AdminOrgUnit, error] {
	return iteratePages(ctx, params,
		func(p ListOrgUnitsParams) int { return p.Offset },
		func(p *ListOrgUnitsParams, off int) { p.Offset = off },
		func(ctx context.Context, p *ListOrgUnitsParams) (core.Page[AdminOrgUnit], error) {
			return s.List(ctx, orgID, p)
		},
	)
}

// Create creates an organization unit
// (POST /api/v1/organizations/{orgId}/units, CreateAdminOrgUnit).
func (s *OrgUnitsService) Create(ctx context.Context, orgID string, req CreateAdminOrgUnitRequest) (*AdminOrgUnitDetails, error) {
	orgSeg, err := pathSeg("orgID", orgID)
	if err != nil {
		return nil, err
	}
	return doData[AdminOrgUnitDetails](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/organizations/" + orgSeg + "/units",
		Body:   req,
	})
}

// PromoteHubUnit promotes an existing hub unit into an organization unit
// (POST /api/v1/organizations/{orgId}/units/promote, PromoteAdminHubUnitToOrgUnit).
func (s *OrgUnitsService) PromoteHubUnit(ctx context.Context, orgID string, req PromoteAdminHubUnitRequest) (*AdminPromoteHubUnitResult, error) {
	orgSeg, err := pathSeg("orgID", orgID)
	if err != nil {
		return nil, err
	}
	return doData[AdminPromoteHubUnitResult](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/organizations/" + orgSeg + "/units/promote",
		Body:   req,
	})
}

// Get fetches an organization unit by ID
// (GET /api/v1/organizations/{orgId}/units/{id}, GetAdminOrgUnit).
func (s *OrgUnitsService) Get(ctx context.Context, orgID, id string) (*AdminOrgUnitDetails, error) {
	orgSeg, err := pathSeg("orgID", orgID)
	if err != nil {
		return nil, err
	}
	idSeg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminOrgUnitDetails](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/organizations/" + orgSeg + "/units/" + idSeg,
	})
}

// Update updates an organization unit
// (PUT /api/v1/organizations/{orgId}/units/{id}, UpdateAdminOrgUnit).
func (s *OrgUnitsService) Update(ctx context.Context, orgID, id string, req UpdateAdminOrgUnitRequest) (*AdminOrgUnitDetails, error) {
	orgSeg, err := pathSeg("orgID", orgID)
	if err != nil {
		return nil, err
	}
	idSeg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminOrgUnitDetails](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/organizations/" + orgSeg + "/units/" + idSeg,
		Body:   req,
	})
}

// Delete deletes an organization unit
// (DELETE /api/v1/organizations/{orgId}/units/{id}, DeleteAdminOrgUnit).
func (s *OrgUnitsService) Delete(ctx context.Context, orgID, id string) error {
	orgSeg, err := pathSeg("orgID", orgID)
	if err != nil {
		return err
	}
	idSeg, err := pathSeg("id", id)
	if err != nil {
		return err
	}
	return doEmpty(ctx, s.client, core.Request{
		Method: http.MethodDelete,
		Path:   "/api/v1/organizations/" + orgSeg + "/units/" + idSeg,
	})
}

// ListHubs lists hub publication statuses for an organization unit
// (GET /api/v1/organizations/{orgId}/units/{id}/hubs, ListAdminOrgUnitHubs).
func (s *OrgUnitsService) ListHubs(ctx context.Context, orgID, id string) ([]AdminOrgUnitHubStatus, error) {
	orgSeg, err := pathSeg("orgID", orgID)
	if err != nil {
		return nil, err
	}
	idSeg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doSlice[AdminOrgUnitHubStatus](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/organizations/" + orgSeg + "/units/" + idSeg + "/hubs",
	})
}

// PublishToHubs publishes an organization unit to one or more hubs
// (POST /api/v1/organizations/{orgId}/units/{id}/hubs, PublishAdminOrgUnitToHubs).
func (s *OrgUnitsService) PublishToHubs(ctx context.Context, orgID, id string, req PublishAdminOrgUnitToHubsRequest) ([]AdminOrgUnitHubPublishOutcome, error) {
	orgSeg, err := pathSeg("orgID", orgID)
	if err != nil {
		return nil, err
	}
	idSeg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doSlice[AdminOrgUnitHubPublishOutcome](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/organizations/" + orgSeg + "/units/" + idSeg + "/hubs",
		Body:   req,
	})
}

// SetHubs reconciles the set of hubs where an organization unit is published
// (PUT /api/v1/organizations/{orgId}/units/{id}/hubs, SetAdminOrgUnitHubs).
func (s *OrgUnitsService) SetHubs(ctx context.Context, orgID, id string, req SetAdminOrgUnitHubsRequest) ([]AdminOrgUnitHubPublishOutcome, error) {
	orgSeg, err := pathSeg("orgID", orgID)
	if err != nil {
		return nil, err
	}
	idSeg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doSlice[AdminOrgUnitHubPublishOutcome](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/organizations/" + orgSeg + "/units/" + idSeg + "/hubs",
		Body:   req,
	})
}

// UnpublishFromHub unpublishes an organization unit from a specific hub
// (DELETE /api/v1/organizations/{orgId}/units/{id}/hubs/{hubId}, UnpublishAdminOrgUnitFromHub).
func (s *OrgUnitsService) UnpublishFromHub(ctx context.Context, orgID, id, hubID string) (*AdminOrgUnitHubPublishOutcome, error) {
	orgSeg, err := pathSeg("orgID", orgID)
	if err != nil {
		return nil, err
	}
	idSeg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	hubSeg, err := pathSeg("hubID", hubID)
	if err != nil {
		return nil, err
	}
	return doData[AdminOrgUnitHubPublishOutcome](ctx, s.client, core.Request{
		Method: http.MethodDelete,
		Path:   "/api/v1/organizations/" + orgSeg + "/units/" + idSeg + "/hubs/" + hubSeg,
	})
}

// LinkHubUnit links a standalone hub unit to an organization unit
// (POST /api/v1/organizations/{orgId}/units/{id}/link-hub-unit, LinkAdminHubUnitToOrgUnit).
func (s *OrgUnitsService) LinkHubUnit(ctx context.Context, orgID, id string, req LinkAdminHubUnitRequest) (*AdminOrgUnitLinkResult, error) {
	orgSeg, err := pathSeg("orgID", orgID)
	if err != nil {
		return nil, err
	}
	idSeg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminOrgUnitLinkResult](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/organizations/" + orgSeg + "/units/" + idSeg + "/link-hub-unit",
		Body:   req,
	})
}

// PreviewLinkHubUnit previews linking a standalone hub unit to an organization unit
// (POST /api/v1/organizations/{orgId}/units/{id}/link-hub-unit/preview, PreviewAdminLinkHubUnitToOrgUnit).
func (s *OrgUnitsService) PreviewLinkHubUnit(ctx context.Context, orgID, id string, req PreviewAdminLinkHubUnitRequest) (*AdminOrgUnitLinkPreview, error) {
	orgSeg, err := pathSeg("orgID", orgID)
	if err != nil {
		return nil, err
	}
	idSeg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminOrgUnitLinkPreview](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/organizations/" + orgSeg + "/units/" + idSeg + "/link-hub-unit/preview",
		Body:   req,
	})
}

// ReplaceVariants replaces variants on an organization unit
// (PUT /api/v1/organizations/{orgId}/units/{id}/variants, ReplaceAdminOrgUnitVariants).
func (s *OrgUnitsService) ReplaceVariants(ctx context.Context, orgID, id string, req ReplaceAdminOrgUnitVariantsRequest) (*AdminOrgUnitVariants, error) {
	orgSeg, err := pathSeg("orgID", orgID)
	if err != nil {
		return nil, err
	}
	idSeg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminOrgUnitVariants](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/organizations/" + orgSeg + "/units/" + idSeg + "/variants",
		Body:   req,
	})
}

// --- Units (9 operations) ---

// UnitsService provides access to Hub Catalog Unit operations (9 operations).
type UnitsService struct {
	client *Client
}

// ListUnitsParams filters GET /api/v1/units (ListAdminUnits).
type ListUnitsParams struct {
	Limit                   int
	Offset                  int
	Query                   string
	SortBy                  string
	SortDirection           string
	HubID                   string
	HubIDs                  []string
	OrganizationID          string
	OrgUnitID               string
	Kinds                   []string
	Statuses                []string
	FulfillmentRequirements []string
	HasContentCategory      *bool
}

// CheckSlugAvailabilityParams configures GET /api/v1/units/{id}/slug-availability.
type CheckSlugAvailabilityParams struct {
	Slug string
}

// List returns a page of hub units (GET /api/v1/units, ListAdminUnits).
func (s *UnitsService) List(ctx context.Context, params *ListUnitsParams) (core.Page[AdminUnit], error) {
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetInt("limit", params.Limit).
			SetInt("offset", params.Offset).
			Set("query", params.Query).
			Set("sort_by", params.SortBy).
			Set("sort_direction", params.SortDirection)
		if len(params.HubIDs) > 0 {
			qb.AddRepeated("hub_id", params.HubIDs)
		} else {
			qb.Set("hub_id", params.HubID)
		}
		qb.Set("organization_id", params.OrganizationID).
			Set("org_unit_id", params.OrgUnitID).
			AddRepeated("kind", params.Kinds).
			AddRepeated("status", params.Statuses).
			AddRepeated("fulfillment_requirement", params.FulfillmentRequirements).
			SetBoolPtr("has_content_category", params.HasContentCategory)
	}
	return doPage[AdminUnit](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/units",
		Query:  qb.Values(),
	})
}

// All returns a lazy Go 1.23 iterator over hub units.
func (s *UnitsService) All(ctx context.Context, params *ListUnitsParams) iter.Seq2[AdminUnit, error] {
	return iteratePages(ctx, params,
		func(p ListUnitsParams) int { return p.Offset },
		func(p *ListUnitsParams, off int) { p.Offset = off },
		s.List,
	)
}

// Create creates a hub unit (POST /api/v1/units, CreateAdminUnit).
func (s *UnitsService) Create(ctx context.Context, req CreateAdminUnitRequest) (*AdminUnit, error) {
	return doData[AdminUnit](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/units",
		Body:   req,
	})
}

// Get fetches a hub unit by ID (GET /api/v1/units/{id}, GetAdminUnit).
func (s *UnitsService) Get(ctx context.Context, id string) (*AdminUnit, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminUnit](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/units/" + seg,
	})
}

// Update updates a hub unit (PUT /api/v1/units/{id}, UpdateAdminUnit).
func (s *UnitsService) Update(ctx context.Context, id string, req UpdateAdminUnitRequest) (*AdminUnit, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminUnit](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/units/" + seg,
		Body:   req,
	})
}

// Delete deletes a hub unit (DELETE /api/v1/units/{id}, DeleteAdminUnit).
func (s *UnitsService) Delete(ctx context.Context, id string) error {
	seg, err := pathSeg("id", id)
	if err != nil {
		return err
	}
	return doEmpty(ctx, s.client, core.Request{
		Method: http.MethodDelete,
		Path:   "/api/v1/units/" + seg,
	})
}

// UpdateHubOffer partially updates hub-owned offer fields on a linked hub unit
// (PATCH /api/v1/units/{id}/hub-offer, UpdateAdminUnitHubOffer).
func (s *UnitsService) UpdateHubOffer(ctx context.Context, id string, req UpdateAdminHubOfferRequest) (*AdminHubOffer, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminHubOffer](ctx, s.client, core.Request{
		Method: http.MethodPatch,
		Path:   "/api/v1/units/" + seg + "/hub-offer",
		Body:   req,
	})
}

// UpdateSlug updates a unit's URL slug (PUT /api/v1/units/{id}/slug, UpdateAdminUnitSlug).
func (s *UnitsService) UpdateSlug(ctx context.Context, id string, req UpdateAdminSlugRequest) (*AdminSlug, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminSlug](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/units/" + seg + "/slug",
		Body:   req,
	})
}

// CheckSlugAvailability checks whether a slug is available for a unit
// (GET /api/v1/units/{id}/slug-availability, GetAdminUnitSlugAvailability).
func (s *UnitsService) CheckSlugAvailability(ctx context.Context, id string, params *CheckSlugAvailabilityParams) (*AdminSlugAvailability, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("slug", params.Slug)
	}
	return doData[AdminSlugAvailability](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/units/" + seg + "/slug-availability",
		Query:  qb.Values(),
	})
}

// ReplaceVariants replaces a hub unit's variants
// (PUT /api/v1/units/{id}/variants, ReplaceAdminUnitVariants).
func (s *UnitsService) ReplaceVariants(ctx context.Context, id string, req ReplaceAdminUnitVariantsRequest) (*AdminUnitVariants, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminUnitVariants](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/units/" + seg + "/variants",
		Body:   req,
	})
}

// --- UnitFulfillmentSettings (4 operations) ---

// UnitFulfillmentSettingsService manages per-unit fulfillment overrides (4 operations).
type UnitFulfillmentSettingsService struct {
	client *Client
}

// ListCapacityConflictsParams configures GET /api/v1/units/{unitId}/fulfillment-settings/capacity-conflicts.
type ListCapacityConflictsParams struct {
	Capacity *int64
}

// Get fetches unit fulfillment settings
// (GET /api/v1/units/{unitId}/fulfillment-settings, GetAdminUnitFulfillmentSettings).
func (s *UnitFulfillmentSettingsService) Get(ctx context.Context, unitID string) (*AdminUnitFulfillmentSettings, error) {
	seg, err := pathSeg("unitID", unitID)
	if err != nil {
		return nil, err
	}
	return doData[AdminUnitFulfillmentSettings](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/units/" + seg + "/fulfillment-settings",
	})
}

// Update replaces unit fulfillment settings
// (PUT /api/v1/units/{unitId}/fulfillment-settings, UpdateAdminUnitFulfillmentSettings).
func (s *UnitFulfillmentSettingsService) Update(ctx context.Context, unitID string, req AdminUnitFulfillmentSettings) (*AdminUnitFulfillmentSettings, error) {
	seg, err := pathSeg("unitID", unitID)
	if err != nil {
		return nil, err
	}
	return doData[AdminUnitFulfillmentSettings](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/units/" + seg + "/fulfillment-settings",
		Body:   req,
	})
}

// Delete removes unit fulfillment settings
// (DELETE /api/v1/units/{unitId}/fulfillment-settings, DeleteAdminUnitFulfillmentSettings).
func (s *UnitFulfillmentSettingsService) Delete(ctx context.Context, unitID string) (*AdminUnitFulfillmentSettings, error) {
	seg, err := pathSeg("unitID", unitID)
	if err != nil {
		return nil, err
	}
	return doData[AdminUnitFulfillmentSettings](ctx, s.client, core.Request{
		Method: http.MethodDelete,
		Path:   "/api/v1/units/" + seg + "/fulfillment-settings",
	})
}

// ListCapacityConflicts lists booking conflicts for a proposed unit capacity
// (GET /api/v1/units/{unitId}/fulfillment-settings/capacity-conflicts, ListAdminUnitCapacityConflicts).
func (s *UnitFulfillmentSettingsService) ListCapacityConflicts(ctx context.Context, unitID string, params *ListCapacityConflictsParams) ([]AdminBookingConflict, error) {
	seg, err := pathSeg("unitID", unitID)
	if err != nil {
		return nil, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetInt64Ptr("capacity", params.Capacity)
	}
	return doSlice[AdminBookingConflict](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/units/" + seg + "/fulfillment-settings/capacity-conflicts",
		Query:  qb.Values(),
	})
}
