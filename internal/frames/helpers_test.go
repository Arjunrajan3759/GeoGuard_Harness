package frames_test

import (
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/frames"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil"
)

func transform(t *testing.T, target, source geom.FrameID, translationM geom.Vec3, rotation geom.Rotation) geom.RigidTransform {
	t.Helper()
	value, err := geom.NewRigidTransform(target, source, translationM, rotation)
	if err != nil {
		t.Fatal(err)
	}
	return value
}
func get(t *testing.T, g *frames.Graph, target, source geom.FrameID) geom.RigidTransform {
	t.Helper()
	value, err := g.Get(target, source)
	if err != nil {
		t.Fatal(err)
	}
	return value
}
func register(t *testing.T, g *frames.Graph, value geom.RigidTransform) {
	t.Helper()
	if err := g.Register(value); err != nil {
		t.Fatal(err)
	}
}
func inverse(t *testing.T, value geom.RigidTransform) geom.RigidTransform {
	t.Helper()
	result, err := value.Inverse()
	if err != nil {
		t.Fatal(err)
	}
	return result
}
func compose(t *testing.T, a, b geom.RigidTransform) geom.RigidTransform {
	t.Helper()
	result, err := a.Compose(b)
	if err != nil {
		t.Fatal(err)
	}
	return result
}
func closeFloat(t *testing.T, got, want, tol float64) {
	t.Helper()
	if !testutil.AlmostEqual(got, want, tol) {
		t.Fatalf("got %.17g want %.17g tolerance %g", got, want, tol)
	}
}
func closeTransform(t *testing.T, got, want geom.RigidTransform) {
	t.Helper()
	if got.Target() != want.Target() || got.Source() != want.Source() {
		t.Fatal("frame labels differ")
	}
	for i, v := range got.TranslationM() {
		closeFloat(t, v, want.TranslationM()[i], 1e-9)
	}
	closeFloat(t, got.Rotation().AngleTo(want.Rotation()), 0, 1e-9)
}
func requireCode(t *testing.T, err error, code gerr.Code) {
	t.Helper()
	structured, ok := gerr.As(err)
	if !ok || structured.Code != code {
		t.Fatalf("want %s got %v", code, err)
	}
}
