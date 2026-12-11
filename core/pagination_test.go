package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/code-visionary/d.universe-go/core"
)

func TestIterateMultiPageEarlyBreakAndErrors(t *testing.T) {
	t.Run("walks multiple pages lazily", func(t *testing.T) {
		var fetchedOffsets []int
		seq := core.Iterate(context.Background(), func(_ context.Context, offset int) (core.Page[string], error) {
			fetchedOffsets = append(fetchedOffsets, offset)
			switch offset {
			case 0:
				return core.Page[string]{Data: []string{"a", "b"}, Total: 5, Limit: 2, Offset: 0, HasMore: true}, nil
			case 2:
				return core.Page[string]{Data: []string{"c", "d"}, Total: 5, Limit: 2, Offset: 2, HasMore: true}, nil
			case 4:
				return core.Page[string]{Data: []string{"e"}, Total: 5, Limit: 2, Offset: 4, HasMore: false}, nil
			default:
				t.Fatalf("unexpected offset %d", offset)
				return core.Page[string]{}, nil
			}
		})

		got, err := core.Collect(seq)
		if err != nil {
			t.Fatalf("Collect failed: %v", err)
		}
		want := []string{"a", "b", "c", "d", "e"}
		if len(got) != len(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("got[%d]=%q, want %q", i, got[i], want[i])
			}
		}
		if len(fetchedOffsets) != 3 {
			t.Errorf("fetched %d pages, want 3", len(fetchedOffsets))
		}
	})

	t.Run("early break stops fetching further pages", func(t *testing.T) {
		pagesFetched := 0
		seq := core.Iterate(context.Background(), func(_ context.Context, offset int) (core.Page[int], error) {
			pagesFetched++
			return core.Page[int]{Data: []int{offset + 1, offset + 2}, Limit: 2, Offset: offset, HasMore: true}, nil
		})

		var collected []int
		for item, err := range seq {
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			collected = append(collected, item)
			if len(collected) == 2 {
				break
			}
		}
		if pagesFetched != 1 {
			t.Errorf("pagesFetched = %d, want 1 after early break", pagesFetched)
		}
	})

	t.Run("propagates fetch errors on subsequent page", func(t *testing.T) {
		boom := errors.New("upstream failed")
		seq := core.Iterate(context.Background(), func(_ context.Context, offset int) (core.Page[string], error) {
			if offset == 0 {
				return core.Page[string]{Data: []string{"first"}, Offset: 0, HasMore: true}, nil
			}
			return core.Page[string]{}, boom
		})

		var seen []string
		var gotErr error
		for item, err := range seq {
			if err != nil {
				gotErr = err
				break
			}
			seen = append(seen, item)
		}
		if len(seen) != 1 || seen[0] != "first" {
			t.Errorf("seen = %v, want [first]", seen)
		}
		if !errors.Is(gotErr, boom) {
			t.Errorf("gotErr = %v, want %v", gotErr, boom)
		}
	})

	t.Run("respects context cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		called := false
		seq := core.Iterate(ctx, func(_ context.Context, _ int) (core.Page[string], error) {
			called = true
			return core.Page[string]{}, nil
		})

		_, err := core.Collect(seq)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
		if called {
			t.Errorf("fetchPage should not be called when ctx is already cancelled")
		}
	})

	t.Run("terminates safely when HasMore is true with empty data", func(t *testing.T) {
		calls := 0
		seq := core.Iterate(context.Background(), func(_ context.Context, offset int) (core.Page[string], error) {
			calls++
			return core.Page[string]{Data: nil, Offset: offset, HasMore: true}, nil
		})
		got, err := core.Collect(seq)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 0 || calls != 1 {
			t.Errorf("got=%v calls=%d, want empty and 1 call", got, calls)
		}
	})
}
