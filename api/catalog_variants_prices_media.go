package api

import (
	"context"
	"iter"
	"net/http"

	"github.com/code-visionary/d.universe-go/core"
)

// --- Variants (6 operations) ---

// VariantsService provides access to Variant operations (6 operations).
type VariantsService struct {
	client *Client
}

// ListVariantsParams filters GET /api/v1/variants (ListAdminVariants).
type ListVariantsParams struct {
	Limit          int
	Offset         int
	Query          string
	SortBy         string
	SortDirection  string
	IDs            []string
	UnitIDs        []string
	HubIDs         []string
	Statuses       []string
	SKUsOrBarcodes []string
	OnlyDefault    string
}

// List returns a page of variants (GET /api/v1/variants, ListAdminVariants).
func (s *VariantsService) List(ctx context.Context, params *ListVariantsParams) (core.Page[AdminVariant], error) {
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetInt("limit", params.Limit).
			SetInt("offset", params.Offset).
			Set("query", params.Query).
			Set("sort_by", params.SortBy).
			Set("sort_direction", params.SortDirection).
			AddRepeated("id", params.IDs).
			AddRepeated("unit_id", params.UnitIDs).
			AddRepeated("hub_id", params.HubIDs).
			AddRepeated("status", params.Statuses).
			AddRepeated("sku_or_barcode", params.SKUsOrBarcodes).
			Set("only_default", params.OnlyDefault)
	}
	return doPage[AdminVariant](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/variants",
		Query:  qb.Values(),
	})
}

// All returns a lazy Go 1.23 iterator over variants.
func (s *VariantsService) All(ctx context.Context, params *ListVariantsParams) iter.Seq2[AdminVariant, error] {
	return core.Iterate(ctx, func(ctx context.Context, offset int) (core.Page[AdminVariant], error) {
		p := ListVariantsParams{}
		if params != nil {
			p = *params
		}
		p.Offset = offset
		return s.List(ctx, &p)
	})
}

// Create creates a variant (POST /api/v1/variants, CreateAdminVariant).
func (s *VariantsService) Create(ctx context.Context, req CreateAdminVariantRequest) (*AdminVariant, error) {
	return doData[AdminVariant](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/variants",
		Body:   req,
	})
}

// Get fetches a variant by ID (GET /api/v1/variants/{id}, GetAdminVariant).
func (s *VariantsService) Get(ctx context.Context, id string) (*AdminVariant, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminVariant](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/variants/" + seg,
	})
}

// Update updates a variant (PUT /api/v1/variants/{id}, UpdateAdminVariant).
func (s *VariantsService) Update(ctx context.Context, id string, req UpdateAdminVariantRequest) (*AdminVariant, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminVariant](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/variants/" + seg,
		Body:   req,
	})
}

// Delete deletes a variant (DELETE /api/v1/variants/{id}, DeleteAdminVariant).
func (s *VariantsService) Delete(ctx context.Context, id string) error {
	seg, err := pathSeg("id", id)
	if err != nil {
		return err
	}
	return doEmpty(ctx, s.client, core.Request{
		Method: http.MethodDelete,
		Path:   "/api/v1/variants/" + seg,
	})
}

// SetDefault marks a variant as the default variant for its unit
// (POST /api/v1/variants/{id}/default, SetAdminDefaultVariant).
func (s *VariantsService) SetDefault(ctx context.Context, id string) (*AdminVariant, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminVariant](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/variants/" + seg + "/default",
	})
}

// --- Prices (4 operations) ---

// PricesService provides access to Price operations (4 operations).
type PricesService struct {
	client *Client
}

// ListPricesParams filters GET /api/v1/prices (ListAdminPrices).
type ListPricesParams struct {
	Limit   int
	Offset  int
	IDs     []string
	CityIDs []string
	HubIDs  []string
	Active  *bool
}

// List returns a page of prices (GET /api/v1/prices, ListAdminPrices).
func (s *PricesService) List(ctx context.Context, params *ListPricesParams) (core.Page[AdminPrice], error) {
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetInt("limit", params.Limit).
			SetInt("offset", params.Offset).
			SetCSV("ids", params.IDs).
			SetCSV("city_ids", params.CityIDs).
			SetCSV("hub_ids", params.HubIDs).
			SetBoolPtr("active", params.Active)
	}
	return doPage[AdminPrice](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/prices",
		Query:  qb.Values(),
	})
}

// All returns a lazy Go 1.23 iterator over prices.
func (s *PricesService) All(ctx context.Context, params *ListPricesParams) iter.Seq2[AdminPrice, error] {
	return core.Iterate(ctx, func(ctx context.Context, offset int) (core.Page[AdminPrice], error) {
		p := ListPricesParams{}
		if params != nil {
			p = *params
		}
		p.Offset = offset
		return s.List(ctx, &p)
	})
}

// Create creates a price (POST /api/v1/prices, CreateAdminPrice).
func (s *PricesService) Create(ctx context.Context, req CreateAdminPriceRequest) (*AdminPrice, error) {
	return doData[AdminPrice](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/prices",
		Body:   req,
	})
}

// Get fetches a price by ID (GET /api/v1/prices/{id}, GetAdminPrice).
func (s *PricesService) Get(ctx context.Context, id string) (*AdminPrice, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminPrice](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/prices/" + seg,
	})
}

// Update updates a price (PUT /api/v1/prices/{id}, UpdateAdminPrice).
func (s *PricesService) Update(ctx context.Context, id string, req UpdateAdminPriceRequest) (*AdminPrice, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminPrice](ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/prices/" + seg,
		Body:   req,
	})
}

// --- Media (10 operations + presigned upload helpers) ---

// MediaService provides access to Media and signed upload operations (10 operations).
type MediaService struct {
	client *Client
}

// ListEntitiesMediaParams filters GET /api/v1/media (ListAdminEntitiesMedia).
type ListEntitiesMediaParams struct {
	EntityType      string
	EntityIDs       []string
	MediaCategories []string
	OnlyPrimary     *bool
}

// ListEntityMediaParams filters GET /api/v1/media/entity/{entityType}/{entityId}.
type ListEntityMediaParams struct {
	Limit           int
	Offset          int
	MediaCategories []string
	OnlyPrimary     *bool
}

// ReorderMediaItem specifies the new display order for a media record.
type ReorderMediaItem struct {
	ID           string `json:"id"`
	DisplayOrder int    `json:"display_order"`
}

// UploadFileParams combines presigned upload creation, binary transfer, and media registration.
type UploadFileParams struct {
	Filename     string
	ContentType  string
	Content      []byte
	Category     *string
	AltText      *string
	Description  *string
	DisplayOrder *int64
	IsPrimary    *bool
	Tags         []string
	CTA          *AdminMediaCTA
}

// List returns media across entities (GET /api/v1/media, ListAdminEntitiesMedia).
func (s *MediaService) List(ctx context.Context, params *ListEntitiesMediaParams) (core.Page[AdminMedia], error) {
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.Set("entity_type", params.EntityType).
			SetCSV("entity_ids", params.EntityIDs).
			SetCSV("media_categories", params.MediaCategories).
			SetBoolPtr("only_primary", params.OnlyPrimary)
	}
	return doPage[AdminMedia](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/media",
		Query:  qb.Values(),
	})
}

// ListForEntity returns a page of media for a single entity
// (GET /api/v1/media/entity/{entityType}/{entityId}, ListAdminEntityMedia).
func (s *MediaService) ListForEntity(ctx context.Context, entityType, entityID string, params *ListEntityMediaParams) (core.Page[AdminMedia], error) {
	etSeg, err := pathSeg("entityType", entityType)
	if err != nil {
		return core.Page[AdminMedia]{}, err
	}
	idSeg, err := pathSeg("entityID", entityID)
	if err != nil {
		return core.Page[AdminMedia]{}, err
	}
	qb := core.NewQueryBuilder()
	if params != nil {
		qb.SetInt("limit", params.Limit).
			SetInt("offset", params.Offset).
			SetCSV("mediaCategories", params.MediaCategories).
			SetBoolPtr("onlyPrimary", params.OnlyPrimary)
	}
	return doPage[AdminMedia](ctx, s.client, core.Request{
		Method: http.MethodGet,
		Path:   "/api/v1/media/entity/" + etSeg + "/" + idSeg,
		Query:  qb.Values(),
	})
}

// AllForEntity returns a lazy Go 1.23 iterator over media for a single entity.
func (s *MediaService) AllForEntity(ctx context.Context, entityType, entityID string, params *ListEntityMediaParams) iter.Seq2[AdminMedia, error] {
	return core.Iterate(ctx, func(ctx context.Context, offset int) (core.Page[AdminMedia], error) {
		p := ListEntityMediaParams{}
		if params != nil {
			p = *params
		}
		p.Offset = offset
		return s.ListForEntity(ctx, entityType, entityID, &p)
	})
}

// BulkDeleteForEntity deletes all media associated with an entity
// (DELETE /api/v1/media/entity/{entityType}/{entityId}, BulkDeleteAdminEntityMedia).
func (s *MediaService) BulkDeleteForEntity(ctx context.Context, entityType, entityID string) error {
	etSeg, err := pathSeg("entityType", entityType)
	if err != nil {
		return err
	}
	idSeg, err := pathSeg("entityID", entityID)
	if err != nil {
		return err
	}
	return doEmpty(ctx, s.client, core.Request{
		Method: http.MethodDelete,
		Path:   "/api/v1/media/entity/" + etSeg + "/" + idSeg,
	})
}

// Register registers an uploaded file as entity media
// (POST /api/v1/media/entity/{entityType}/{entityId}, UploadAdminEntityMedia).
func (s *MediaService) Register(ctx context.Context, entityType, entityID string, req UploadAdminEntityMediaRequest) (*AdminMedia, error) {
	etSeg, err := pathSeg("entityType", entityType)
	if err != nil {
		return nil, err
	}
	idSeg, err := pathSeg("entityID", entityID)
	if err != nil {
		return nil, err
	}
	return doData[AdminMedia](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/media/entity/" + etSeg + "/" + idSeg,
		Body:   req,
	})
}

// RegisterBatch registers 1 to 20 uploaded files atomically as entity media
// (POST /api/v1/media/entity/{entityType}/{entityId}/batch, UploadAdminEntityMediaBatch).
func (s *MediaService) RegisterBatch(ctx context.Context, entityType, entityID string, req UploadAdminEntityMediaBatchRequest) ([]AdminMedia, error) {
	etSeg, err := pathSeg("entityType", entityType)
	if err != nil {
		return nil, err
	}
	idSeg, err := pathSeg("entityID", entityID)
	if err != nil {
		return nil, err
	}
	return doSlice[AdminMedia](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/media/entity/" + etSeg + "/" + idSeg + "/batch",
		Body:   req,
	})
}

// Reorder updates display ordering of entity media
// (PUT /api/v1/media/entity/{entityType}/{entityId}/reorder, ReorderAdminEntityMedia).
func (s *MediaService) Reorder(ctx context.Context, entityType, entityID string, items []ReorderMediaItem) error {
	etSeg, err := pathSeg("entityType", entityType)
	if err != nil {
		return err
	}
	idSeg, err := pathSeg("entityID", entityID)
	if err != nil {
		return err
	}
	return doEmpty(ctx, s.client, core.Request{
		Method: http.MethodPut,
		Path:   "/api/v1/media/entity/" + etSeg + "/" + idSeg + "/reorder",
		Body:   items,
	})
}

// CreateUpload requests a presigned upload URL for a single media file
// (POST /api/v1/media/entity/{entityType}/{entityId}/uploads, CreateAdminEntityMediaUpload).
func (s *MediaService) CreateUpload(ctx context.Context, entityType, entityID string, req CreateAdminMediaUploadRequest) (*AdminMediaUpload, error) {
	etSeg, err := pathSeg("entityType", entityType)
	if err != nil {
		return nil, err
	}
	idSeg, err := pathSeg("entityID", entityID)
	if err != nil {
		return nil, err
	}
	return doData[AdminMediaUpload](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/media/entity/" + etSeg + "/" + idSeg + "/uploads",
		Body:   req,
	})
}

// CreateUploadsBatch requests presigned upload URLs for 1 to 20 media files
// (POST /api/v1/media/entity/{entityType}/{entityId}/uploads/batch, CreateAdminEntityMediaUploads).
func (s *MediaService) CreateUploadsBatch(ctx context.Context, entityType, entityID string, req CreateAdminMediaUploadsRequest) ([]AdminMediaUpload, error) {
	etSeg, err := pathSeg("entityType", entityType)
	if err != nil {
		return nil, err
	}
	idSeg, err := pathSeg("entityID", entityID)
	if err != nil {
		return nil, err
	}
	return doSlice[AdminMediaUpload](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/media/entity/" + etSeg + "/" + idSeg + "/uploads/batch",
		Body:   req,
	})
}

// Delete deletes a media item by ID (DELETE /api/v1/media/{id}, DeleteAdminMedia).
func (s *MediaService) Delete(ctx context.Context, id string) error {
	seg, err := pathSeg("id", id)
	if err != nil {
		return err
	}
	return doEmpty(ctx, s.client, core.Request{
		Method: http.MethodDelete,
		Path:   "/api/v1/media/" + seg,
	})
}

// Update updates metadata or category of a media item (PATCH /api/v1/media/{id}, UpdateAdminMedia).
func (s *MediaService) Update(ctx context.Context, id string, req UpdateAdminMediaRequest) (*AdminMedia, error) {
	seg, err := pathSeg("id", id)
	if err != nil {
		return nil, err
	}
	return doData[AdminMedia](ctx, s.client, core.Request{
		Method: http.MethodPatch,
		Path:   "/api/v1/media/" + seg,
		Body:   req,
	})
}

// UploadBytes transfers raw file bytes directly to the presigned storage URL returned
// by CreateUpload or CreateUploadsBatch, carrying all required upload headers verbatim.
func (s *MediaService) UploadBytes(ctx context.Context, upload AdminMediaUpload, content []byte) error {
	headers := make(http.Header, len(upload.Headers))
	var ct string
	for k, v := range upload.Headers {
		if http.CanonicalHeaderKey(k) == "Content-Type" {
			ct = v
		}
		headers.Set(k, v)
	}
	method := upload.Method
	if method == "" {
		method = http.MethodPut
	}
	return doEmpty(ctx, s.client, core.Request{
		Method:          method,
		Path:            upload.UploadURL,
		Headers:         headers,
		Body:            content,
		ContentType:     ct,
		Accept:          "*/*",
		Unauthenticated: true,
	})
}

// UploadFile performs the complete 3-step signed upload flow for an entity:
// CreateUpload -> UploadBytes to presigned storage URL -> Register.
func (s *MediaService) UploadFile(ctx context.Context, entityType, entityID string, params UploadFileParams) (*AdminMedia, error) {
	createReq := CreateAdminMediaUploadRequest{
		Filename: params.Filename,
		FileSize: int64(len(params.Content)),
	}
	if params.ContentType != "" {
		createReq.ContentType = core.Ptr(params.ContentType)
	}
	upload, err := s.CreateUpload(ctx, entityType, entityID, createReq)
	if err != nil {
		return nil, err
	}
	if err := s.UploadBytes(ctx, *upload, params.Content); err != nil {
		return nil, err
	}
	return s.Register(ctx, entityType, entityID, UploadAdminEntityMediaRequest{
		UploadKey:    upload.UploadKey,
		Filename:     params.Filename,
		Category:     params.Category,
		AltText:      params.AltText,
		Description:  params.Description,
		DisplayOrder: params.DisplayOrder,
		IsPrimary:    params.IsPrimary,
		Tags:         params.Tags,
		CTA:          params.CTA,
	})
}

// UploadMultipart sends a multipart/form-data payload to POST /api/v1/media/entity/{entityType}/{entityId}
// using core.MultipartBody.
func (s *MediaService) UploadMultipart(ctx context.Context, entityType, entityID string, body *core.MultipartBody) (*AdminMedia, error) {
	etSeg, err := pathSeg("entityType", entityType)
	if err != nil {
		return nil, err
	}
	idSeg, err := pathSeg("entityID", entityID)
	if err != nil {
		return nil, err
	}
	return doData[AdminMedia](ctx, s.client, core.Request{
		Method: http.MethodPost,
		Path:   "/api/v1/media/entity/" + etSeg + "/" + idSeg,
		Body:   body,
	})
}
