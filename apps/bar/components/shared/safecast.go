package shared

import (
	"fmt"
	"math"
)

// SafeUint16 converts an int to uint16, returning an error if the value is out of range.
func SafeUint16(v int) (uint16, error) {
	if v < 0 || v > math.MaxUint16 {
		return 0, fmt.Errorf("value %d overflows uint16", v)
	}
	return uint16(v), nil
}

	// SafeUint32 converts an int to uint32, returning an error if the value is out of range.
func SafeUint32(v int) (uint32, error) {
	if v < 0 || v > math.MaxUint32 {
		return 0, fmt.Errorf("value %d overflows uint32", v)
	}
	return uint32(v), nil
}

// SafeInt16 converts an int to int16, returning an error if the value is out of range.
func SafeInt16(v int) (int16, error) {
	if v < math.MinInt16 || v > math.MaxInt16 {
		return 0, fmt.Errorf("value %d overflows int16", v)
	}
	return int16(v), nil
}

// SafeUint64FromInt64 converts an int64 to uint64, returning an error if the value is negative.
func SafeUint64FromInt64(v int64) (uint64, error) {
	if v < 0 {
		return 0, fmt.Errorf("value %d overflows uint64", v)
	}
	return uint64(v), nil
}
