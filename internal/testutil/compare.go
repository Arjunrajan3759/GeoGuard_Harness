// Package testutil contains test-only comparison and golden-data utilities.
// Production packages must not import it.
package testutil

import "math"

// AlmostEqual compares finite values using an absolute tolerance in their units.
// Invalid or negative tolerances and non-finite operands never compare equal.
func AlmostEqual(a, b, tol float64) bool {
	return !math.IsNaN(a) && !math.IsNaN(b) && !math.IsNaN(tol) &&
		!math.IsInf(a, 0) && !math.IsInf(b, 0) && !math.IsInf(tol, 0) &&
		tol >= 0 && math.Abs(a-b) <= tol
}
