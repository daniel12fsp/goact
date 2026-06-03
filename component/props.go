package component

import (
	"fmt"
	"hash/fnv"
	"reflect"
	"time"
)

// PropsBox wraps a props value with fingerprinting, deep-copy, and budget tracking.
type PropsBox[P any] struct {
	props       P
	fingerprint uint64
	budget      time.Duration
}

// NewPropsBox creates a PropsBox with the given initial props.
func NewPropsBox[P any](props P) *PropsBox[P] {
	return &PropsBox[P]{
		props:       props,
		fingerprint: fingerprintOf(props),
	}
}

// Get returns the current props value.
func (b *PropsBox[P]) Get() P { return b.props }

// Fingerprint returns the current props fingerprint.
func (b *PropsBox[P]) Fingerprint() uint64 { return b.fingerprint }

// Set updates the props and recalculates the fingerprint.
func (b *PropsBox[P]) Set(props P) {
	b.props = props
	b.fingerprint = fingerprintOf(props)
}

// Changed returns true when newProps has a different fingerprint than the stored props.
func (b *PropsBox[P]) Changed(newProps P) bool {
	return b.fingerprint != fingerprintOf(newProps)
}

// ErrMismatch is returned when a props fingerprint does not match the expected value.
type ErrMismatch struct {
	Expected uint64
	Actual   uint64
}

func (e ErrMismatch) Error() string {
	return fmt.Sprintf("props fingerprint mismatch: expected %d, actual %d", e.Expected, e.Actual)
}

// VerifyFingerprint checks that the current fingerprint matches expected.
// Returns ErrMismatch if they differ.
func (b *PropsBox[P]) VerifyFingerprint(expected uint64) error {
	if b.fingerprint != expected {
		return ErrMismatch{Expected: expected, Actual: b.fingerprint}
	}
	return nil
}

// DeepCopy returns a deep copy of the current props value.
func (b *PropsBox[P]) DeepCopy() P {
	return deepCopy(b.props)
}

// Budget returns the current time budget for props processing.
func (b *PropsBox[P]) Budget() time.Duration { return b.budget }

// SetBudget sets the time budget for props processing.
func (b *PropsBox[P]) SetBudget(d time.Duration) { b.budget = d }

// fingerprintOf computes a deterministic hash of v using FNV-1a.
func fingerprintOf(v any) uint64 {
	h := fnv.New64a()
	if _, err := fmt.Fprint(h, v); err != nil {
		panic(fmt.Sprintf("fingerprintOf: Fprint failed: %v", err))
	}
	return h.Sum64()
}

// deepCopy creates a deep copy of v using reflection.
func deepCopy[T any](v T) T {
	src := reflect.ValueOf(v)
	dst := reflect.New(src.Type()).Elem()
	deepCopyValue(dst, src)
	v, ok := dst.Interface().(T)
	if !ok {
		var zero T
		return zero
	}
	return v
}

func deepCopyValue(dst, src reflect.Value) {
	switch src.Kind() {
	case reflect.Pointer:
		if src.IsNil() {
			return
		}
		dst.Set(reflect.New(src.Type().Elem()))
		deepCopyValue(dst.Elem(), src.Elem())

	case reflect.Struct:
		for i := 0; i < src.NumField(); i++ {
			deepCopyValue(dst.Field(i), src.Field(i))
		}

	case reflect.Slice:
		if src.IsNil() {
			return
		}
		dst.Set(reflect.MakeSlice(src.Type(), src.Len(), src.Cap()))
		for i := 0; i < src.Len(); i++ {
			deepCopyValue(dst.Index(i), src.Index(i))
		}

	case reflect.Map:
		if src.IsNil() {
			return
		}
		dst.Set(reflect.MakeMap(src.Type()))
		for _, key := range src.MapKeys() {
			valDst := reflect.New(src.Type().Elem()).Elem()
			deepCopyValue(valDst, src.MapIndex(key))
			dst.SetMapIndex(key, valDst)
		}

	case reflect.Array:
		for i := 0; i < src.Len(); i++ {
			deepCopyValue(dst.Index(i), src.Index(i))
		}

	default:
		dst.Set(src)
	}
}
