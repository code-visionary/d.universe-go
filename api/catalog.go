package api

import (
	"context"
	"iter"
	"net/http"

	"github.com/code-visionary/d.universe-go/core"
)

// CatalogService groups all 60 Catalog & Media operations into cohesive sub-services.
type CatalogService struct {
	Categories              *CategoriesService
	ContentCategories       *ContentCategoriesService
	Properties              *PropertiesService
	Templates               *TemplatesService
	OrgUnits                *OrgUnitsService
	Units                   *UnitsService
	UnitFulfillmentSettings *UnitFulfillmentSettingsService
	Variants                *VariantsService
	Prices                  *PricesService
	Media                   *MediaService
}

func newCatalogService(c *Client) *CatalogService {
	return &CatalogService{
		Categories:              &CategoriesService{client: c},
		ContentCategories:       &ContentCategoriesService{client: c},
		Properties:              &PropertiesService{client: c},
		Templates:               &TemplatesService{client: c},
		OrgUnits:                &OrgUnitsService{client: c},
		Units:                   &UnitsService{client: c},
		UnitFulfillmentSettings: &UnitFulfillmentSettingsService{client: c},
		Variants:                &VariantsService{client: c},
		Prices:                  &PricesService{client: c},
		Media:                   &MediaService{client: c},
	}
}

// --- Categories (2 operations) ---

// CategoriesService provides access to Category operations (2 operations).
type CategoriesService struct {
	client *Client
}

// ListCategoriesParams filters GET /api/v1/categories (ListAdminCategories).
type ListCategoriesParams struct {
	Limit         int
	Offset        int
	Query         string
	SortBy        string
	SortDirection string
	For           string
	Kind          string
	HubID         string
	Levels        []string
	IDs           []string
	Codes         []string
}

// List returns a single page of categories (GET /api/v1/categories, ListAdminCategories).
func (s *CategoriesService) List(ctx context.Context, params *ListCategoriesParams) (core.Page[AdminCategory], error) {
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetInt("limit", params.Limit).
			SetInt("offset", params.Offset).
			Set("query", params.Query).
			Set("sort_by", params.SortBy).
			Set("sort_direction", params.SortDirection).
			Set("for", params.For).
			Set("kind", params.Kind).
			Set("hub_id", params.HubID).
			AddRepeated("level", params.Levels).
			AddRepeated("id", params.IDs).
			AddRepeated("code", params.Codes)
	}
	return doPage[AdminCategory](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/categories",
		Query:  qb.Values(),
	})
}

// All returns a lazy Go 1.23 iterator over categories matching params.
func (s *CategoriesService) All(ctx context.Context, params *ListCategoriesParams) iter.Seq2[AdminCategory, error] {
	return core.Iterate(ctx, func(ctx context.Context, offset int) (core.Page[AdminCategory], error) {
		p := ListCategoriesParams{}
		if params != nil {
			p = *params
		}
		p.Offset = offset
		return s.List(ctx, &p)
	})
}

// Get fetches a category by ID (GET /api/v1/categories/{id}, GetAdminCategory).
func (s *CategoriesService) Get(ctx context.Context, id string) (*AdminCategory, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminCategory](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/categories/" + seg,
	})
}

// --- ContentCategories (3 operations) ---

// ContentCategoriesService provides access to Content Category operations (3 operations).
type ContentCategoriesService struct {
	client *Client
}

// ListContentCategoriesParams filters GET /api/v1/content-categories (ListAdminContentCategories).
type ListContentCategoriesParams struct {
	Limit         int
	Offset        int
	Query         string
	SortBy        string
	SortDirection string
	ParentID      string
	Roots         string
	Leaves        string
	Mirrors       string
	Kind          string
	IDs           []string
}

// GetContentCategoryPropertiesParams filters GET /api/v1/content-categories/{id}/properties.
type GetContentCategoryPropertiesParams struct {
	HubID          string
	OrganizationID string
}

// List returns a page of content categories (GET /api/v1/content-categories, ListAdminContentCategories).
func (s *ContentCategoriesService) List(ctx context.Context, params *ListContentCategoriesParams) (core.Page[AdminContentCategory], error) {
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetInt("limit", params.Limit).
			SetInt("offset", params.Offset).
			Set("query", params.Query).
			Set("sort_by", params.SortBy).
			Set("sort_direction", params.SortDirection).
			Set("parent_id", params.ParentID).
			Set("roots", params.Roots).
			Set("leaves", params.Leaves).
			Set("mirrors", params.Mirrors).
			Set("kind", params.Kind).
			AddRepeated("id", params.IDs)
	}
	return doPage[AdminContentCategory](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/content-categories",
		Query:  qb.Values(),
	})
}

// All returns a lazy Go 1.23 iterator over content categories.
func (s *ContentCategoriesService) All(ctx context.Context, params *ListContentCategoriesParams) iter.Seq2[AdminContentCategory, error] {
	return core.Iterate(ctx, func(ctx context.Context, offset int) (core.Page[AdminContentCategory], error) {
		p := ListContentCategoriesParams{}
		if params != nil {
			p = *params
		}
		p.Offset = offset
		return s.List(ctx, &p)
	})
}

// Get fetches a content category by ID (GET /api/v1/content-categories/{id}, GetAdminContentCategory).
func (s *ContentCategoriesService) Get(ctx context.Context, id string) (*AdminContentCategoryDetail, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminContentCategoryDetail](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/content-categories/" + seg,
	})
}

// ListProperties fetches properties associated with a content category
// (GET /api/v1/content-categories/{id}/properties, GetAdminContentCategoryProperties).
func (s *ContentCategoriesService) ListProperties(ctx context.Context, id string, params *GetContentCategoryPropertiesParams) ([]AdminCategoryProperty, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("hub_id", params.HubID).Set("organization_id", params.OrganizationID)
	}
	return doSlice[AdminCategoryProperty](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/content-categories/" + seg + "/properties",
		Query:  qb.Values(),
	})
}

// --- Properties (6 operations) ---

// PropertiesService provides access to Property and Property Value operations (6 operations).
type PropertiesService struct {
	client *Client
}

// ListPropertiesParams filters GET /api/v1/properties (ListAdminProperties).
type ListPropertiesParams struct {
	Limit          int
	Offset         int
	Query          string
	SortBy         string
	SortDirection  string
	HubID          string
	OrganizationID string
	Statuses       []string
	ValueTypes     []string
}

// GetPropertyParams configures GET /api/v1/properties/{id} (GetAdminProperty).
type GetPropertyParams struct {
	HubID          string
	OrganizationID string
}

// GetPropertyMainColorParams configures GET /api/v1/properties/{id}/main-color.
type GetPropertyMainColorParams struct {
	Hex            string
	HubID          string
	OrganizationID string
}

// ListPropertyValuesParams filters GET /api/v1/properties/{id}/values.
type ListPropertyValuesParams struct {
	Limit             int
	Offset            int
	Query             string
	SortBy            string
	SortDirection     string
	HubID             string
	OrganizationID    string
	Statuses          []string
	ContentCategoryID string
}

// List returns a page of properties (GET /api/v1/properties, ListAdminProperties).
func (s *PropertiesService) List(ctx context.Context, params *ListPropertiesParams) (core.Page[AdminProperty], error) {
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetInt("limit", params.Limit).
			SetInt("offset", params.Offset).
			Set("query", params.Query).
			Set("sort_by", params.SortBy).
			Set("sort_direction", params.SortDirection).
			Set("hub_id", params.HubID).
			Set("organization_id", params.OrganizationID).
			AddRepeated("status", params.Statuses).
			AddRepeated("value_type", params.ValueTypes)
	}
	return doPage[AdminProperty](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/properties",
		Query:  qb.Values(),
	})
}

// All returns a lazy Go 1.23 iterator over properties.
func (s *PropertiesService) All(ctx context.Context, params *ListPropertiesParams) iter.Seq2[AdminProperty, error] {
	return core.Iterate(ctx, func(ctx context.Context, offset int) (core.Page[AdminProperty], error) {
		p := ListPropertiesParams{}
		if params != nil {
			p = *params
		}
		p.Offset = offset
		return s.List(ctx, &p)
	})
}

// Resolve resolves or creates a property (POST /api/v1/properties/resolve, ResolveAdminProperty).
func (s *PropertiesService) Resolve(ctx context.Context, req ResolveAdminPropertyRequest) (*AdminProperty, error) {
	return doData[AdminProperty](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/properties/resolve",
		Body:   req,
	})
}

// Get fetches a property by ID (GET /api/v1/properties/{id}, GetAdminProperty).
func (s *PropertiesService) Get(ctx context.Context, id string, params *GetPropertyParams) (*AdminProperty, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("hub_id", params.HubID).Set("organization_id", params.OrganizationID)
	}
	return doData[AdminProperty](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/properties/" + seg,
		Query:  qb.Values(),
	})
}

// GetMainColor resolves the nearest main color property value for a hex color
// (GET /api/v1/properties/{id}/main-color, GetAdminPropertyMainColor).
func (s *PropertiesService) GetMainColor(ctx context.Context, id string, params *GetPropertyMainColorParams) (*AdminPropertyValue, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("hex", params.Hex).
			Set("hub_id", params.HubID).
			Set("organization_id", params.OrganizationID)
	}
	return doData[AdminPropertyValue](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/properties/" + seg + "/main-color",
		Query:  qb.Values(),
	})
}

// ListValues lists values of a property (GET /api/v1/properties/{id}/values, ListAdminPropertyValues).
func (s *PropertiesService) ListValues(ctx context.Context, id string, params *ListPropertyValuesParams) (core.Page[AdminPropertyValue], error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return core.Page[AdminPropertyValue]{}, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetInt("limit", params.Limit).
			SetInt("offset", params.Offset).
			Set("query", params.Query).
			Set("sort_by", params.SortBy).
			Set("sort_direction", params.SortDirection).
			Set("hub_id", params.HubID).
			Set("organization_id", params.OrganizationID).
			AddRepeated("status", params.Statuses).
			Set("content_category_id", params.ContentCategoryID)
	}
	return doPage[AdminPropertyValue](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/properties/" + seg + "/values",
		Query:  qb.Values(),
	})
}

// AllValues returns a lazy Go 1.23 iterator over property values.
func (s *PropertiesService) AllValues(ctx context.Context, id string, params *ListPropertyValuesParams) iter.Seq2[AdminPropertyValue, error] {
	return core.Iterate(ctx, func(ctx context.Context, offset int) (core.Page[AdminPropertyValue], error) {
		p := ListPropertyValuesParams{}
		if params != nil {
			p = *params
		}
		p.Offset = offset
		return s.ListValues(ctx, id, &p)
	})
}

// ResolveValue resolves or creates a value for a property
// (POST /api/v1/properties/{id}/values/resolve, ResolveAdminPropertyValue).
func (s *PropertiesService) ResolveValue(ctx context.Context, id string, req ResolveAdminPropertyValueRequest) (*AdminPropertyValue, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminPropertyValue](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/properties/" + seg + "/values/resolve",
		Body:   req,
	})
}

// --- Templates (2 operations) ---

// TemplatesService provides access to Catalog Template operations (2 operations).
type TemplatesService struct {
	client *Client
}

// ListTemplatesParams filters GET /api/v1/templates (ListAdminTemplates).
type ListTemplatesParams struct {
	Limit  int
	Offset int
	Scope  string
	Type   string
	HubID  string
}

// List returns a page of templates (GET /api/v1/templates, ListAdminTemplates).
func (s *TemplatesService) List(ctx context.Context, params *ListTemplatesParams) (core.Page[AdminTemplate], error) {
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetInt("limit", params.Limit).
			SetInt("offset", params.Offset).
			Set("scope", params.Scope).
			Set("type", params.Type).
			Set("hub_id", params.HubID)
	}
	return doPage[AdminTemplate](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/templates",
		Query:  qb.Values(),
	})
}

// All returns a lazy Go 1.23 iterator over templates.
func (s *TemplatesService) All(ctx context.Context, params *ListTemplatesParams) iter.Seq2[AdminTemplate, error] {
	return core.Iterate(ctx, func(ctx context.Context, offset int) (core.Page[AdminTemplate], error) {
		p := ListTemplatesParams{}
		if params != nil {
			p = *params
		}
		p.Offset = offset
		return s.List(ctx, &p)
	})
}

// Get fetches a template by ID (GET /api/v1/templates/{id}, GetAdminTemplate).
func (s *TemplatesService) Get(ctx context.Context, id string) (*AdminTemplate, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminTemplate](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/templates/" + seg,
	})
}
