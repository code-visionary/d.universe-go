package core

import (
	"context"
	"iter"
)

// Page holds a single offset-paginated page matching ADR 0063 PaginationMetadata.
type Page[T any] struct {
	Data    []T  `json:"data"`
	Total   int  `json:"total"`
	Limit   int  `json:"limit"`
	Offset  int  `json:"offset"`
	HasMore bool `json:"has_more"`
}

// PageFetcher fetches a single page starting at the given offset.
type PageFetcher[T any] func(ctx context.Context, offset int) (Page[T], error)

// Iterate lazily walks all pages returned by fetchPage as a Go 1.23+ iter.Seq2.
// Iteration stops immediately when the caller breaks out of range, when ctx is
// cancelled, when fetchPage returns an error, or when HasMore is false.
func Iterate[T any](ctx context.Context, fetchPage PageFetcher[T]) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		offset := 0

		for {
			if err := ctx.Err(); err != nil {
				yield(zero, err)
				return
			}

			page, err := fetchPage(ctx, offset)
			if err != nil {
				yield(zero, err)
				return
			}

			for _, item := range page.Data {
				if !yield(item, nil) {
					return
				}
			}

			if !page.HasMore || len(page.Data) == 0 {
				return
			}

			nextOffset := page.Offset + len(page.Data)
			if nextOffset <= offset {
				nextOffset = offset + len(page.Data)
			}
			offset = nextOffset
		}
	}
}

// Collect drains seq into a slice, returning the first error encountered.
func Collect[T any](seq iter.Seq2[T, error]) ([]T, error) {
	var items []T
	for item, err := range seq {
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
