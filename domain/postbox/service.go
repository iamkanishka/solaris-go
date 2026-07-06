package postbox

import (
	"context"
	"fmt"

	"github.com/iamkanishka/solaris-go/internal/transport"
	"github.com/iamkanishka/solaris-go/pkg/pagination"
)

// Service handles the secure postbox regulatory document delivery endpoints.
type Service struct {
	http *transport.HTTPClient
}

// NewService creates a Service backed by the given HTTP client.
func NewService(hc *transport.HTTPClient) *Service { return &Service{http: hc} }

// ListPersonItems lists all postbox items for a person.
func (s *Service) ListPersonItems(_ context.Context, personID string, params transport.ListParams) *pagination.PageIter[Item] {
	return pagination.NewPageIter(func(ctx context.Context, after *string) (*pagination.Page[Item], error) {
		q := params.ToQuery()
		if after != nil {
			q["after"] = *after
		}
		var page pagination.Page[Item]
		return &page, s.http.ListPage(ctx, "/v1/persons/"+personID+"/postbox_items", q, &page)
	})
}

// GetPersonItem retrieves a specific postbox item.
func (s *Service) GetPersonItem(ctx context.Context, personID, itemID string) (*Item, error) {
	var out Item
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/persons/%s/postbox_items/%s", personID, itemID), &out, nil)
}

// AcknowledgePersonItem marks a postbox item as acknowledged.
func (s *Service) AcknowledgePersonItem(ctx context.Context, personID, itemID string) (*Item, error) {
	var out Item
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/persons/%s/postbox_items/%s/acknowledge", personID, itemID),
		map[string]string{}, &out, nil)
}

// ListBusinessItems lists all postbox items for a business.
func (s *Service) ListBusinessItems(_ context.Context, businessID string, params transport.ListParams) *pagination.PageIter[Item] {
	return pagination.NewPageIter(func(ctx context.Context, after *string) (*pagination.Page[Item], error) {
		q := params.ToQuery()
		if after != nil {
			q["after"] = *after
		}
		var page pagination.Page[Item]
		return &page, s.http.ListPage(ctx, "/v1/businesses/"+businessID+"/postbox_items", q, &page)
	})
}

// GetBusinessItem retrieves a specific postbox item for a business.
func (s *Service) GetBusinessItem(ctx context.Context, businessID, itemID string) (*Item, error) {
	var out Item
	return &out, s.http.Get(ctx,
		fmt.Sprintf("/v1/businesses/%s/postbox_items/%s", businessID, itemID), &out, nil)
}

// AcknowledgeBusinessItem marks a business postbox item as acknowledged.
func (s *Service) AcknowledgeBusinessItem(ctx context.Context, businessID, itemID string) (*Item, error) {
	var out Item
	return &out, s.http.Post(ctx,
		fmt.Sprintf("/v1/businesses/%s/postbox_items/%s/acknowledge", businessID, itemID),
		map[string]string{}, &out, nil)
}
