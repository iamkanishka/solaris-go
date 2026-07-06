// Package pagination provides generic cursor-based pagination primitives.
package pagination

import "context"

// Meta contains cursor metadata for a paginated response.
type Meta struct {
	Total        *int    `json:"total,omitempty"`
	NextPage     *string `json:"next_page"`
	PreviousPage *string `json:"previous_page"`
}

// Page is a typed paginated response envelope.
type Page[T any] struct {
	Data []T  `json:"data"`
	Meta Meta `json:"meta"`
}

// PageIter is a lazy cursor-based iterator over paginated API responses.
//
//	iter := client.Persons.List(ctx, solaris.ListParams{})
//	for iter.Next(ctx) {
//	    for _, p := range iter.Page().Data { process(p) }
//	}
//	if err := iter.Err(); err != nil { log.Fatal(err) }
type PageIter[T any] struct {
	fetch   func(ctx context.Context, after *string) (*Page[T], error)
	current *Page[T]
	after   *string
	started bool
	done    bool
	err     error
}

// NewPageIter constructs a PageIter from a fetch function.
// The fetch function is called once per page; after is nil on the first call.
func NewPageIter[T any](fetch func(ctx context.Context, after *string) (*Page[T], error)) *PageIter[T] {
	return &PageIter[T]{fetch: fetch}
}

// Next fetches the next page. Returns false when exhausted or on error.
func (it *PageIter[T]) Next(ctx context.Context) bool {
	if it.done {
		return false
	}
	if it.started && it.after == nil {
		it.done = true
		return false
	}
	it.started = true

	page, err := it.fetch(ctx, it.after)
	if err != nil {
		it.err = err
		it.done = true
		return false
	}

	it.current = page
	it.after = page.Meta.NextPage
	if it.after == nil {
		it.done = true
	}
	return true
}

// Page returns the most recently fetched page.
// Must only be called after Next returns true.
func (it *PageIter[T]) Page() *Page[T] { return it.current }

// Err returns the first error encountered during iteration, or nil.
func (it *PageIter[T]) Err() error { return it.err }

// All collects every item across all pages into a slice.
// For large datasets prefer iterating with Next to avoid high memory usage.
func (it *PageIter[T]) All(ctx context.Context) ([]T, error) {
	var out []T
	for it.Next(ctx) {
		out = append(out, it.Page().Data...)
	}
	return out, it.Err()
}
