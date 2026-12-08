package geom

import "github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"

// Matrix exports a row-major homogeneous TTargetFromSource acting on column
// vectors [x_m,y_m,z_m,1]. Translation is in meters; bottom row is [0,0,0,1].
// It returns an error for an invalid zero-value transform.
func (t RigidTransform) Matrix() ([4][4]float64, error) {
	if err := t.validate(); err != nil {
		return [4][4]float64{}, err
	}
	rotation := t.rotation.Matrix()
	var matrix [4][4]float64
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			matrix[i][j] = rotation[i][j]
		}
		matrix[i][3] = t.translationM[i]
	}
	matrix[3][3] = 1
	return matrix, nil
}

// RigidTransformFromMatrix imports a finite row-major TTargetFromSource with
// translation in meters and explicit target/source frame IDs. It rejects projective
// bottom rows exactly and validates proper rotation at the existing 1e-9 tolerance.
func RigidTransformFromMatrix(target, source FrameID, matrix [4][4]float64) (RigidTransform, error) {
	if err := validateFrame(target); err != nil {
		return RigidTransform{}, err
	}
	if err := validateFrame(source); err != nil {
		return RigidTransform{}, err
	}
	for _, row := range matrix {
		for _, value := range row {
			if !finite(value) {
				return RigidTransform{}, invalid(gerr.NonFiniteInput, "homogeneous matrix contains NaN or infinity")
			}
		}
	}
	if matrix[3] != [4]float64{0, 0, 0, 1} {
		return RigidTransform{}, invalid(gerr.SchemaValidationError, "homogeneous matrix bottom row must be [0,0,0,1]")
	}
	var rotationMatrix Mat3
	for i := range rotationMatrix {
		for j := range rotationMatrix[i] {
			rotationMatrix[i][j] = matrix[i][j]
		}
	}
	rotation, err := RotationFromMatrix(rotationMatrix)
	if err != nil {
		return RigidTransform{}, err
	}
	return NewRigidTransform(target, source, Vec3{matrix[0][3], matrix[1][3], matrix[2][3]}, rotation)
}
