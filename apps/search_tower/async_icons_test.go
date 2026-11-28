package searchtower

import (
	"context"
	"image"
	"image/color"
	"sync/atomic"
	"testing"
	"time"
)

type contextResolverFunc func(context.Context, string, string, int) image.Image

func (f contextResolverFunc) ResolveContext(ctx context.Context, name, theme string, size int) image.Image {
	return f(ctx, name, theme, size)
}

func TestAsyncIconsDoNotBlockAndDeduplicate(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	ready := make(chan struct{}, 1)
	var calls atomic.Int32
	resolver := contextResolverFunc(func(ctx context.Context, _, _ string, _ int) image.Image {
		calls.Add(1)
		close(started)
		select {
		case <-release:
			return image.NewUniform(color.White)
		case <-ctx.Done():
			return nil
		}
	})
	provider := NewAsyncIconProvider(context.Background(), resolver, func() { ready <- struct{}{} })
	defer provider.Stop()
	img, err := provider.GetImage("editor", 20)
	checkIndexError(t, err)
	if img == nil {
		t.Fatal("missing fallback")
	}
	<-started
	for range 10 {
		_, err := provider.GetImage("editor", 20)
		checkIndexError(t, err)
	}
	if calls.Load() != 1 {
		t.Fatal("duplicate icon work")
	}
	close(release)
	select {
	case <-ready:
	case <-time.After(time.Second):
		t.Fatal("icon completion not published")
	}
	first, err := provider.GetImage("editor", 20)
	checkIndexError(t, err)
	second, err := provider.GetImage("editor", 20)
	checkIndexError(t, err)
	if first != second || calls.Load() != 1 {
		t.Fatal("resolved icon not cached")
	}
}

func TestAsyncIconsBoundQueueAndCancel(t *testing.T) {
	started := make(chan struct{})
	var calls atomic.Int32
	provider := NewAsyncIconProvider(context.Background(), contextResolverFunc(func(ctx context.Context, _, _ string, _ int) image.Image {
		calls.Add(1)
		close(started)
		<-ctx.Done()
		return nil
	}), func() { t.Error("cancelled icon published") })
	if _, err := provider.GetImage("blocked", 0); err != nil {
		t.Fatal(err)
	}
	<-started
	for i := range 100 {
		if _, err := provider.GetImage(string(rune('a'+i)), 20); err != nil {
			t.Fatal(err)
		}
	}
	if len(provider.requests) != cap(provider.requests) {
		t.Fatal("queue not exercised")
	}
	provider.Stop()
	provider.Stop()
	if calls.Load() != 1 {
		t.Fatal("cancelled worker started more work")
	}
	if _, err := provider.GetImage("after-stop", 20); err != nil {
		t.Fatal(err)
	}
}

func TestAsyncIconsCacheMissingResults(t *testing.T) {
	ready := make(chan struct{}, 1)
	provider := NewAsyncIconProvider(context.Background(), nil, func() { ready <- struct{}{} })
	defer provider.Stop()
	if _, err := provider.GetImage("missing", 0); err != nil {
		t.Fatal(err)
	}
	<-ready
	first, err := provider.GetImage("missing", 20)
	if err != nil {
		t.Fatal(err)
	}
	second, err := provider.GetImage("missing", 20)
	if err != nil || first != second {
		t.Fatal("negative result not cached")
	}
}
