package testutil_test

import (
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil"
	"testing"
)

func TestGoldenFiles(t *testing.T) {
	t.Parallel()
	rotations, err := testutil.LoadGolden[testutil.RotationCase]("../../testdata/golden/rotations.json")
	if err != nil {
		t.Fatal(err)
	}
	transforms, err := testutil.LoadGolden[testutil.TransformCase]("../../testdata/golden/transforms.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(rotations.Cases) < 1000 || len(transforms.Cases) < 1000 {
		t.Fatal("need at least 1000 cases per golden file")
	}
	if rotations.Generator == "" || transforms.Generator == "" || rotations.SciPy == "" || transforms.NumPy == "" {
		t.Fatal("missing provenance")
	}
	// Independent hand-known first vectors guard against swapped conventions in the generator.
	first := rotations.Cases[0]
	if !testutil.AlmostEqual(first.RotatedVector[1], 1, 1e-9) || !testutil.AlmostEqual(first.RotatedVector[0], 0, 1e-9) {
		t.Fatal("90-degree z rotation must map x to y")
	}
	firstT := transforms.Cases[0]
	for i, want := range [3]float64{1, 3, 3} {
		if !testutil.AlmostEqual(firstT.PointTargetM[i], want, 1e-9) {
			t.Fatal("known transform mismatch")
		}
	}
}

func TestGoldenLoaderErrors(t *testing.T) {
	t.Parallel()
	if _, err := testutil.LoadGolden[testutil.RotationCase]("missing.json"); err == nil {
		t.Fatal("missing file accepted")
	}
	for _, data := range []string{`{`, `{"unknown":1}`, `{} {}`, `{} garbage`} {
		if _, err := testutil.DecodeGolden[testutil.RotationCase]([]byte(data)); err == nil {
			t.Fatalf("accepted %q", data)
		}
	}
}
