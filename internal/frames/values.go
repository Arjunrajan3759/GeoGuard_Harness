package frames

import "github.com/Arjunrajan3759/GeoGuard_Harness/internal/geom"

// TransformPoint resolves the point's frame automatically and returns its
// position in target-frame meters. Unknown/disconnected frames return typed errors.
func (g *Graph) TransformPoint(target geom.FrameID, point geom.Point) (geom.Point, error) {
	transform, err := g.Get(target, point.Frame())
	if err != nil {
		return geom.Point{}, err
	}
	return transform.ApplyPoint(point)
}

// TransformDirection resolves the source frame and rotates the unit direction
// into target. Translation is ignored; errors never produce a valid direction.
func (g *Graph) TransformDirection(target geom.FrameID, direction geom.Direction) (geom.Direction, error) {
	transform, err := g.Get(target, direction.Frame())
	if err != nil {
		return geom.Direction{}, err
	}
	return transform.ApplyDirection(direction)
}

// TransformPose resolves the pose's frame and returns its meter position and
// object orientation in target, following TTargetFromSource conventions.
func (g *Graph) TransformPose(target geom.FrameID, pose geom.Pose) (geom.Pose, error) {
	transform, err := g.Get(target, pose.Frame())
	if err != nil {
		return geom.Pose{}, err
	}
	return transform.ApplyPose(pose)
}
