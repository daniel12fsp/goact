// Package flex implements CSS Flexbox content-box layout logic.
//
// # Compatibility Preview
//
// This package provides a CSS Flexbox content-box compatibility preview.
// Layout is computed for horizontal-tb left-to-right writing mode with
// content-box sizing only. The canonical API uses builder functions:
//
//	flex.Row(flex.Child(a), flex.Child(b)).WithContainer(...).Node()
//	flex.Col(flex.Child(a)).WithContainer(...).Node()
//
// # Unsupported Features
//
//   - box-sizing: border-box is explicitly rejected at builder finalization.
//   - Vertical writing modes and RTL direction are out of scope.
//   - CSS flex shorthand is not supported in v1.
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
