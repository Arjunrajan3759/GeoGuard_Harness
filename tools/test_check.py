"""Formatting must compare exact bytes, including newline bytes."""
import importlib.util
from pathlib import Path
import tempfile
import unittest

spec = importlib.util.spec_from_file_location("checks", Path(__file__).with_name("check.py"))
checks = importlib.util.module_from_spec(spec)
spec.loader.exec_module(checks)

class FormatTests(unittest.TestCase):
    def test_exact_format(self):
        for data, expected in [(b"package fixture\n", False), (b"package fixture\r\n", True), (b"package  fixture\n", True)]:
            with self.subTest(data=data), tempfile.TemporaryDirectory() as directory:
                path = Path(directory) / "fixture.go"
                path.write_bytes(data)
                self.assertEqual(bool(checks.unformatted_go_files(Path(directory))), expected)
                self.assertEqual(path.read_bytes(), data)

if __name__ == "__main__":
    unittest.main()
