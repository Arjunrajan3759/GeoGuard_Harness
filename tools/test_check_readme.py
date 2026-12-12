"""Documentation checks use only local, temporary fixtures."""
import importlib.util
from pathlib import Path
import tempfile
import unittest

SPEC = importlib.util.spec_from_file_location("readme_checks", Path(__file__).with_name("check_readme.py"))


class ReadmeChecks(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        self.root = Path(self.directory.name)
        (self.root / "docs").mkdir()
        (self.root / "assets").mkdir()
        self.logo = self.root / "assets/logo.svg"
        self.logo.write_text('<svg xmlns="http://www.w3.org/2000/svg"><title>GeoGuard</title><desc>Logo</desc></svg>', encoding="utf-8")
        self.readme = self.root / "README.md"
        self.readme.write_text('# Project\n[Guide](docs/guide.md#hello-frame)\n<img src="assets/logo.svg">\n', encoding="utf-8")
        self.guide = self.root / "docs/guide.md"
        self.guide.write_text('# Hello `Frame`\n[Home](../README.md#project)\n', encoding="utf-8")
        self.checks = importlib.util.module_from_spec(SPEC)
        SPEC.loader.exec_module(self.checks)

    def test_valid_links_and_anchors(self):
        self.guide.write_text('# Hello `Frame`\n## Repeat\n## Repeat\n[Again](#repeat-1)\n'
                              '[Home][home]\n[home]: ../README.md#project "Home"\n'
                              '`[also not a link](missing.md)`\n'
                              '```markdown\n[not a link](missing.md)\n```\n', encoding="utf-8")
        self.assertEqual(self.checks.check(self.root), [])

    def test_missing_destinations_and_anchors(self):
        for text in ['[bad](missing.md)', '[bad](#missing)', '<img src="missing.png">',
                     '[bad](../README.md#missing)', '[bad][ref]\n[ref]: missing.md']:
            with self.subTest(text=text):
                self.guide.write_text('# Hello `Frame`\n' + text, encoding="utf-8")
                self.assertTrue(self.checks.check(self.root))

    def test_encoded_paths_html_and_duplicate_headings(self):
        (self.root / "docs/space name.md").write_text('A heading\n=========\n', encoding="utf-8")
        self.guide.write_text('# Hello `Frame`\n<a href="space%20name.md#a-heading">space</a>\n'
                              '[space](<space name.md#a-heading>)\n', encoding="utf-8")
        self.assertEqual(self.checks.check(self.root), [])

    def test_logo_missing_malformed_and_unsafe(self):
        head = '<svg xmlns="http://www.w3.org/2000/svg"><title>GeoGuard</title><desc>Logo</desc>'
        for data in ['', '<svg', head + '<script/></svg>', head + '<foreignObject/></svg>',
                     head + '<image href="https://example.com/x.png"/></svg>']:
            with self.subTest(data=data):
                self.logo.write_text(data, encoding="utf-8")
                self.assertTrue(self.checks.check(self.root))
        self.logo.unlink()
        self.assertTrue(self.checks.check(self.root))

    def test_claims_and_warning_context(self):
        for phrase in ['production-ready', 'GUARANTEED', 'A safety system']:
            self.readme.write_text('# Project\n' + phrase, encoding="utf-8")
            self.assertTrue(self.checks.check(self.root))
        self.readme.write_text('# Project\n## Limitations and safety\n> [!WARNING]\n'
                               '> Not a safety system.\n\n### Security\nKeep logs private.\n', encoding="utf-8")
        self.assertEqual(self.checks.check(self.root), [])
        self.readme.write_text('# Project\n> [!WARNING]\n> Not a safety system.\n\n'
                               'A safety system outside the warning.\n', encoding="utf-8")
        self.assertTrue(self.checks.check(self.root))

    def test_contributing_links_are_checked(self):
        contributing = self.root / "CONTRIBUTING.md"
        contributing.write_text('# Contributing\n[Missing](docs/missing.md)', encoding="utf-8")
        self.assertTrue(self.checks.check(self.root))
        contributing.write_text('# Contributing\n[Home](README.md#project)', encoding="utf-8")
        self.assertEqual(self.checks.check(self.root), [])

    def test_readme_emphasis_is_reserved(self):
        for text in ['**Unrelated emphasis**', '<strong>Unrelated emphasis</strong>']:
            self.assertTrue(self.checks.claim_errors(text))
        self.assertEqual(self.checks.claim_errors(
            '**Failed or rejected tool calls never carry a robot command.**\n'
            '> [!WARNING]\n> **Not a safety system.**'), [])


if __name__ == "__main__":
    unittest.main()
