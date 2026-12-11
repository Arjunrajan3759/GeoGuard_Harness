"""Generate references manually: python tools/gen_golden/gen_golden.py

Requires numpy and scipy. Not executed by Go tests, make check, or CI.
"""
import json
from pathlib import Path
import numpy as np
import scipy
from scipy.spatial.transform import Rotation

SEED = 0
COUNT = 1000
ROOT = Path(__file__).resolve().parents[2] / "testdata" / "golden"


def matrix(rotation, translation):
    result = np.eye(4)
    result[:3, :3] = rotation.as_matrix()
    result[:3, 3] = translation
    return result


def main():
    rng = np.random.default_rng(SEED)
    rotations, transforms = [], []
    for index in range(COUNT):
        euler = np.array([0., 0., 90.]) if index == 0 else rng.uniform(-180, 180, 3)
        # Include near-pi and exact-pi cases in each axis for future conversion tests.
        if 1 <= index <= 6:
            euler = np.zeros(3)
            euler[(index - 1) // 2] = 180 if index % 2 else 180 - 1e-8
        rotation = Rotation.from_euler("xyz", euler, degrees=True)
        xyzw = rotation.as_quat(canonical=True)
        vector = np.array([1., 0., 0.]) if index == 0 else rng.normal(size=3)
        rotations.append(dict(quat_wxyz=xyzw[[3, 0, 1, 2]].tolist(),
                              quat_xyzw=xyzw.tolist(), euler_deg=euler.tolist(),
                              matrix=rotation.as_matrix().tolist(), vector=vector.tolist(),
                              rotated_vector=rotation.apply(vector).tolist()))
        translation = np.array([1., 2., 3.]) if index == 0 else rng.uniform(-2, 2, 3)
        point = vector if index == 0 else rng.uniform(-2, 2, 3)
        transform = matrix(rotation, translation)
        other = matrix(Rotation.random(random_state=rng), rng.uniform(-2, 2, 3))
        transforms.append(dict(target="target", source="source",
                               quat_wxyz=xyzw[[3, 0, 1, 2]].tolist(),
                               translation_m=translation.tolist(), point_source_m=point.tolist(),
                               point_target_m=(rotation.apply(point) + translation).tolist(),
                               matrix=transform.tolist(), inverse=np.linalg.inv(transform).tolist(),
                               other_matrix=other.tolist(), composed_matrix=(transform @ other).tolist()))
    ROOT.mkdir(parents=True, exist_ok=True)
    for name, cases in [("rotations", rotations), ("transforms", transforms)]:
        payload = dict(generator="python tools/gen_golden/gen_golden.py", seed=SEED,
                       numpy=np.__version__, scipy=scipy.__version__, cases=cases)
        (ROOT / (name + ".json")).write_text(
            json.dumps(payload, indent=2, allow_nan=False) + "\n", encoding="utf-8", newline="\n")


if __name__ == "__main__":
    import sys
    if "--distortion-only" in sys.argv:
        from distortion import generate
        generate()
    else:
        main()
