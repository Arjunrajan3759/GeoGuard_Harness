package testutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// GoldenFile records the generator and cases without JSON comments.
type GoldenFile[T any] struct {
	Generator string `json:"generator"`
	Seed      int    `json:"seed"`
	NumPy     string `json:"numpy"`
	SciPy     string `json:"scipy"`
	Cases     []T    `json:"cases"`
}

// RotationCase stores explicit WXYZ and XYZW quaternions and scipy reference results.
type RotationCase struct {
	QuatWXYZ      [4]float64    `json:"quat_wxyz"`
	QuatXYZW      [4]float64    `json:"quat_xyzw"`
	EulerDeg      [3]float64    `json:"euler_deg"`
	Matrix        [3][3]float64 `json:"matrix"`
	Vector        [3]float64    `json:"vector"`
	RotatedVector [3]float64    `json:"rotated_vector"`
}

// TransformCase stores TTargetFromSource in meters and a separate composition reference.
type TransformCase struct {
	Target         string        `json:"target"`
	Source         string        `json:"source"`
	QuatWXYZ       [4]float64    `json:"quat_wxyz"`
	TranslationM   [3]float64    `json:"translation_m"`
	PointSourceM   [3]float64    `json:"point_source_m"`
	PointTargetM   [3]float64    `json:"point_target_m"`
	Matrix         [4][4]float64 `json:"matrix"`
	Inverse        [4][4]float64 `json:"inverse"`
	OtherMatrix    [4][4]float64 `json:"other_matrix"`
	ComposedMatrix [4][4]float64 `json:"composed_matrix"`
}

// LoadGolden strictly reads a golden file. It returns errors instead of terminating tests.
func LoadGolden[T any](path string) (GoldenFile[T], error) {
	// #nosec G304 -- Test-only helper; path is supplied by trusted Go tests, never tool input.
	data, err := os.ReadFile(path)
	if err != nil {
		return GoldenFile[T]{}, fmt.Errorf("read golden: %w", err)
	}
	return DecodeGolden[T](data)
}

// DecodeGolden rejects unknown fields and trailing JSON documents.
func DecodeGolden[T any](data []byte) (GoldenFile[T], error) {
	var result GoldenFile[T]
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&result); err != nil {
		return GoldenFile[T]{}, fmt.Errorf("decode golden: %w", err)
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); err != io.EOF {
		return GoldenFile[T]{}, fmt.Errorf("golden must contain exactly one JSON document")
	}
	return result, nil
}
