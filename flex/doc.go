// Package flex implements flexbox layout computation.
//
// Layout is computed for horizontal-tb left-to-right writing mode with
// content-box sizing. The canonical API uses RenderNode metadata:
//
//	flex.WithContainer(node, flex.WithDirection(flex.DirectionRow), ...)
//	flex.WithItem(node, flex.WithItemGrow(1), ...)
//
// The ui package provides the high-level declarative API. The flex
// package provides the low-level layout engine consumed by layout.
//
// # Known Failures
//
// Some compatibility scenarios are tracked as known failures and documented
// in the fixture manifest (testdata/flex_compat/manifest.json). The
// testkit/flexcompat package provides a compatibility status report.
//
// See the compatibility report (testkit/flexcompat.GenerateReport) for a
// summary of all fixture statuses, known failures, and removal conditions.
package flex
