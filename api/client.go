package api

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"net/url"
	"strings"

	"github.com/code-visionary/d.universe-go/core"
)

// ErrInvalidArgument indicates a missing or invalid required argument such as
// an empty path identifier.
var ErrInvalidArgument = errors.New("d.universe api: invalid argument")

// Client is the top-level d. Universe API client covering all 122 public
// integration operations across 9 tags, plus a raw HTTP escape hatch.
type Client struct {
	transport *core.Transport
	initErr   error

	Orders       *OrdersService
	Stock        *StockService
	ExternalRefs *ExternalRefsService
	Catalog      *CatalogService
	Fulfillments *FulfillmentsService
	Agendas      *AgendasService
	Hubs         *HubsService
	Settings     *SettingsService
	Clients      *ClientsService
	Finance      *FinanceService
	OAuth        *OAuthService
}

// NewClient creates a new d. Universe API client using OAuth 2.0 client_credentials.
// Configuration errors (such as an invalid BaseURL or Environment) are deferred to
// Err() and any subsequent API call rather than panicking.
func NewClient(clientID, clientSecret string, opts ...core.Option) *Client {
	c, err := NewClientWithConfig(clientID, clientSecret, opts...)
	if err != nil {
		return newClientWithError(err)
	}
	return c
}

// NewClientWithConfig creates a new d. Universe API client and eagerly returns
// any configuration error.
func NewClientWithConfig(clientID, clientSecret string, opts ...core.Option) (*Client, error) {
	tr, err := core.NewTransport(clientID, clientSecret, opts...)
	if err != nil {
		return nil, err
	}
	return NewClientWithTransport(tr), nil
}

// NewClientWithTransport creates a Client backed by a pre-configured *core.Transport.
func NewClientWithTransport(transport *core.Transport) *Client {
	if transport == nil {
		return newClientWithError(fmt.Errorf("%w: transport must not be nil", core.ErrInvalidConfig))
	}
	c := &Client{transport: transport}
	c.initServices()
	return c
}

func newClientWithError(err error) *Client {
	c := &Client{initErr: err}
	c.initServices()
	return c
}

func (c *Client) initServices() {
	c.Orders = &OrdersService{client: c}
	c.Stock = &StockService{client: c}
	c.ExternalRefs = &ExternalRefsService{client: c}
	c.Catalog = newCatalogService(c)
	c.Fulfillments = &FulfillmentsService{client: c}
	c.Agendas = &AgendasService{client: c}
	c.Hubs = &HubsService{client: c}
	c.Settings = &SettingsService{client: c}
	c.Clients = &ClientsService{client: c}
	c.Finance = &FinanceService{client: c}
	c.OAuth = &OAuthService{client: c}
}

// Err returns any deferred client initialization error (nil when properly configured).
func (c *Client) Err() error {
	if c == nil {
		return fmt.Errorf("%w: nil client", core.ErrInvalidConfig)
	}
	return c.initErr
}

// Transport returns the underlying *core.Transport (nil if client initialization failed).
func (c *Client) Transport() *core.Transport {
	if c == nil {
		return nil
	}
	return c.transport
}

// DoRaw executes an arbitrary request through the client's authenticated,
// retry-safe transport. Use this escape hatch to call newly added endpoints
// without waiting for a typed service wrapper release.
func (c *Client) DoRaw(ctx context.Context, req core.Request) (*core.Response, error) {
	if err := c.checkReady(); err != nil {
		return nil, err
	}
	return c.transport.Do(ctx, req)
}

// DoRawJSON executes an arbitrary request and JSON-unmarshals the response into dst.
func (c *Client) DoRawJSON(ctx context.Context, req core.Request, dst any) error {
	if err := c.checkReady(); err != nil {
		return err
	}
	return c.transport.DoJSON(ctx, req, dst)
}

func (c *Client) checkReady() error {
	if c == nil {
		return fmt.Errorf("%w: nil client", core.ErrInvalidConfig)
	}
	if c.initErr != nil {
		return c.initErr
	}
	if c.transport == nil {
		return fmt.Errorf("%w: transport not initialized", core.ErrInvalidConfig)
	}
	return nil
}

type dataEnvelope[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

type pagedEnvelope[T any] struct {
	Code     int                `json:"code"`
	Message  string             `json:"message"`
	Data     []T                `json:"data"`
	Metadata PaginationMetadata `json:"metadata"`
}

func doData[T any](ctx context.Context, c *Client, req core.Request) (*T, error) {
	if err := c.checkReady(); err != nil {
		return nil, err
	}
	var env dataEnvelope[T]
	if err := c.transport.DoJSON(ctx, req, &env); err != nil {
		return nil, err
	}
	return &env.Data, nil
}

func doSlice[T any](ctx context.Context, c *Client, req core.Request) ([]T, error) {
	if err := c.checkReady(); err != nil {
		return nil, err
	}
	var env dataEnvelope[[]T]
	if err := c.transport.DoJSON(ctx, req, &env); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func doPage[T any](ctx context.Context, c *Client, req core.Request) (core.Page[T], error) {
	if err := c.checkReady(); err != nil {
		return core.Page[T]{}, err
	}
	var env pagedEnvelope[T]
	if err := c.transport.DoJSON(ctx, req, &env); err != nil {
		return core.Page[T]{}, err
	}
	return core.Page[T]{
		Data:    env.Data,
		Total:   int(env.Metadata.Total),
		Limit:   int(env.Metadata.Limit),
		Offset:  int(env.Metadata.Offset),
		HasMore: env.Metadata.HasMore,
	}, nil
}

func doEmpty(ctx context.Context, c *Client, req core.Request) error {
	if err := c.checkReady(); err != nil {
		return err
	}
	_, err := c.transport.Do(ctx, req)
	return err
}

func pathSeg(name, value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || trimmed == "." || trimmed == ".." {
		return "", fmt.Errorf("%w: %s must be a non-empty valid path segment", ErrInvalidArgument, name)
	}
	return url.PathEscape(value), nil
}

// iteratePages snapshots *params once and lazily walks pages via core.Iterate,
// preserving any caller-supplied initial Offset >= 0 without mutating the caller's struct.
func iteratePages[T any, P any](
	ctx context.Context,
	params *P,
	getOffset func(P) int,
	setOffset func(*P, int),
	fetch func(context.Context, *P) (core.Page[T], error),
) iter.Seq2[T, error] {
	var base P
	if params != nil {
		base = *params
	}
	initialOffset := getOffset(base)
	if initialOffset < 0 {
		initialOffset = 0
	}
	return core.Iterate(ctx, func(ctx context.Context, relOffset int) (core.Page[T], error) {
		p := base
		setOffset(&p, initialOffset+relOffset)
		page, err := fetch(ctx, &p)
		if err != nil {
			return core.Page[T]{}, err
		}
		page.Offset = relOffset
		return page, nil
	})
}
