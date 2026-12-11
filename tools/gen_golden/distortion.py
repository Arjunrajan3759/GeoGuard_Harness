"""Manual OpenCV references; invoked by gen_golden.py --distortion-only. Not CI."""
import json
from pathlib import Path
import cv2
import numpy as np

def generate():
    rng = np.random.default_rng(11)
    k = np.array([[500., 0, 320], [0, 515., 240], [0, 0, 1.]])
    cases = []
    for _ in range(1000):
        coeff = rng.uniform(-1, 1, 5) * [.075, .02, .005, .002, .002]
        cvcoeff = coeff[[0, 1, 3, 4, 2]]
        point = np.array([rng.uniform(-.4,.4), rng.uniform(-.25,.25), 1.])
        pixel = cv2.projectPoints(point.reshape(1,1,3), np.zeros(3), np.zeros(3), k, cvcoeff)[0]
        ideal = cv2.undistortPoints(pixel, k, cvcoeff, criteria=(cv2.TERM_CRITERIA_COUNT | cv2.TERM_CRITERIA_EPS, 60, 1e-14))
        cases.append(dict(coefficients=coeff.tolist(), pixel=pixel.reshape(2).tolist(), ideal=ideal.reshape(2).tolist()))
    data = dict(generator="python tools/gen_golden/gen_golden.py --distortion-only", opencv=cv2.__version__, seed=11, coefficient_order="k1,k2,k3,p1,p2", cases=cases)
    (Path(__file__).resolve().parents[2]/"testdata/golden/distortion.json").write_text(json.dumps(data, separators=(",", ":"))+"\n", encoding="utf-8", newline="\n")
