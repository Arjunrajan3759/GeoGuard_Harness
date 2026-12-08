//go:build !debug

package geom

// Inlined away in release builds: no SO(3) invariant check on the hot path.
func checkedRotationMatrix(m Mat3) Mat3 { return m }
