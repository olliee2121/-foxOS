import importlib.util
import json
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SCRIPT = ROOT / "scripts" / "query-kernel-tracks.py"
FIXTURE = ROOT / "scripts" / "tests" / "fixtures" / "releases-sample.json"

spec = importlib.util.spec_from_file_location("query_kernel_tracks", SCRIPT)
if spec is None or spec.loader is None:
    raise RuntimeError("could not load query-kernel-tracks.py")
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


class KernelTrackReportTests(unittest.TestCase):
    def setUp(self):
        self.document = json.loads(FIXTURE.read_text(encoding="utf-8"))

    def test_extracts_latest_tracks_and_omits_eol(self):
        report = module.make_report(self.document, "2026-11-28T00:00:00+00:00")
        self.assertEqual(report["upstream"]["latest_stable"], "7.3.6")
        self.assertEqual(report["upstream"]["mainline_candidate"], "7.4-rc4")
        self.assertEqual(
            [row["version"] for row in report["upstream"]["active_longterm_releases"]],
            ["6.18.65"],
        )
        self.assertEqual(
            [row["version"] for row in report["upstream"]["active_stable_releases"]],
            ["7.3.6"],
        )

    def test_report_never_enables_automatic_install(self):
        report = module.make_report(self.document, "2026-11-28T00:00:00+00:00")
        self.assertFalse(report["policy"]["auto_install"])
        self.assertTrue(report["policy"]["stable_requires_hardware_qualification"])
        self.assertTrue(report["policy"]["keep_known_good_kernel"])

    def test_rejects_missing_stable_version(self):
        self.document["latest_stable"]["version"] = "not-a-kernel-version"
        with self.assertRaises(ValueError):
            module.make_report(self.document, "2026-11-28T00:00:00+00:00")

    def test_rejects_missing_release_list(self):
        with self.assertRaises(ValueError):
            module.make_report({"latest_stable": {"version": "7.3.6"}}, "2026-11-28T00:00:00+00:00")


if __name__ == "__main__":
    unittest.main()
