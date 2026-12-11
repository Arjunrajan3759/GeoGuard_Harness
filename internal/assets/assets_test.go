package assets_test

import (
	"bytes"
	"os"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/assets"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/config"
)

func TestEmbeddedDemo(t *testing.T) {
	t.Parallel()
	disk, err := os.ReadFile("../../configs/demo.yaml")
	if err != nil {
		t.Fatal(err)
	}
	data := assets.Demo()
	if !bytes.Equal(data, disk) {
		t.Fatal("embedded DEMO ONLY calibration drift")
	}
	if _, err := config.Load(data); err != nil {
		t.Fatal(err)
	}
	data[0] = '!'
	if !bytes.Equal(assets.Demo(), disk) {
		t.Fatal("mutable embedded calibration")
	}
}
