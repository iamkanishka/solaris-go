// Package postbox defines the regulatory document delivery aggregate.
package postbox

import "github.com/iamkanishka/solaris-go/internal/transport"

// Item represents a secure postbox message or regulatory document.
type Item struct {
	ID                 string                 `json:"id"`
	Title              string                 `json:"title"`
	Description        string                 `json:"description,omitempty"`
	DocumentType       string                 `json:"document_type"`
	CustomerAccessible bool                   `json:"customer_accessible"`
	Acknowledged       bool                   `json:"acknowledged"`
	AcknowledgedAt     *transport.ISODateTime `json:"acknowledged_at,omitempty"`
	CreatedAt          transport.ISODateTime  `json:"created_at"`
	DocumentID         string                 `json:"document_id,omitempty"`
}
