"""Self-checks for pi_tools.py. Run: python3 .github/scripts/test_pi_tools.py (needs gofmt on PATH)."""
import json, os, shutil, sys, tempfile, unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import pi_tools as T

GO = "package p\n\nfunc F(xs []int, n int) int {\n\ts := 0\n\tfor i := 0; i <= n; i++ {\n\t\ts += xs[i]\n\t}\n\treturn s\n}\n"
DIFF = (
    "diff --git a/p.go b/p.go\nnew file mode 100644\n--- /dev/null\n+++ b/p.go\n@@ -0,0 +1,9 @@\n"
    + "".join("+" + l + "\n" for l in GO.splitlines())
)


@unittest.skipUnless(shutil.which("gofmt"), "gofmt not installed")
class PiTools(unittest.TestCase):
    def setUp(self):
        self.old = os.getcwd()
        self.d = tempfile.mkdtemp()
        os.chdir(self.d)
        open("p.go", "w").write(GO)
        _, valid = T.parse_diff(DIFF)
        json.dump({k: sorted(v) for k, v in valid.items()}, open("valid.json", "w"))

    def tearDown(self):
        os.chdir(self.old)
        shutil.rmtree(self.d)

    def run_finalize(self, findings, tools=None, verdict=None, profile="chill"):
        json.dump({"summary": "s", "findings": findings}, open("raw1.txt", "w"))
        open("raw2.txt", "w").write(json.dumps(verdict) if verdict else "")
        open("lint.txt", "w").write("== gofmt: PASS ==\n")
        json.dump({"Issues": [{"FromLinter": l, "Text": t, "Pos": {"Filename": os.path.join(self.d, p), "Line": n}}
                              for p, n, l, t in (tools or [])]}, open("golangci.json", "w"))
        os.environ["PI_PROFILE"] = profile
        T.cmd_finalize(".")
        return json.load(open("findings.json")), open("summary.md").read()

    def test_json_is_found_in_prose_and_after_braces(self):
        noisy = 'Notes: use `if x {` blocks.\n```json\n{"summary": "s", "findings": [{"id": 1, "path": "a", "body": "b {x}"}]}\n```\nThat is all } done.'
        self.assertEqual(T.extract_json(noisy)["summary"], "s")
        self.assertIsNone(T.extract_json('{"summary": "cut off'))
        self.assertIsNone(T.extract_json("no json here"))

    def test_verdict_lines_and_json(self):
        raw = "CONFIRMED 1: grep shows no lock.\n- REJECTED 2: not a bug\nconfirmed #3 - read the file"
        self.assertEqual(T.verdicts(raw), {1: "grep shows no lock.", 3: "read the file"})
        self.assertEqual(T.verdicts("REJECTED 1: no"), {})  # everything rejected is a usable verdict
        self.assertEqual(T.verdicts('{"confirmed": [{"id": 2, "evidence": "e"}]}'), {2: "e"})
        self.assertIsNone(T.verdicts("I could not decide."))
        self.assertIsNone(T.verdicts('{"confirmed": [{"id": 1, "evidence": "x"}]"}'))  # the slip seen in CI

    def test_line_numbers(self):
        annotated, valid = T.parse_diff(DIFF)
        self.assertEqual(sorted(valid["p.go"]), list(range(1, 10)))
        self.assertIn("    5 | +\tfor i := 0; i <= n; i++ {", annotated)

    def test_prose_suggestion_is_dropped_and_code_is_kept(self):
        self.assertIsNone(T.safe_suggestion("p.go", 5, "Change `i <= n` to `i < n`."))
        self.assertEqual(T.safe_suggestion("p.go", 5, "for i := 0; i < n; i++ {"),
                         ("\tfor i := 0; i <= n; i++ {", "\tfor i := 0; i < n; i++ {"))
        self.assertIsNone(T.safe_suggestion("p.go", 5, "\tfor i := 0; i <= n; i++ {"))  # unchanged
        self.assertIsNone(T.safe_suggestion("README.md", 1, "x"))  # not Go

    def test_inline_comment_shape(self):
        f = {"id": 1, "path": "p.go", "line": 5, "severity": "major", "category": "correctness",
             "title": "Off by one", "body": "Loop reads past the slice.", "suggestion": "for i := 0; i < n; i++ {"}
        placed, summary = self.run_finalize([f], verdict={"confirmed": [{"id": 1, "evidence": "xs[n] is out of range"}]})
        body = placed[0]["body"]
        for part in ("🟠 Major", "🎯 Functional Correctness", "⚡ Quick win", "```diff", "```suggestion", "Committable suggestion",
                     "🤖 Prompt for AI Agents", "untrusted review data", "🧩 Analysis chain"):
            self.assertIn(part, body)
        self.assertIn("## Walkthrough", summary)

    def test_linter_finding_on_changed_line_is_promoted(self):
        placed, _ = self.run_finalize([], tools=[("p.go", 6, "errcheck", "Error return value is not checked")])
        self.assertEqual([(p["path"], p["line"]) for p in placed], [("p.go", 6)])
        self.assertIn("🧰 Tools", placed[0]["body"])

    def test_profile_and_unconfirmed(self):
        fs = [{"id": 1, "path": "p.go", "line": 5, "severity": "minor", "title": "a", "body": "x"},
              {"id": 2, "path": "p.go", "line": 6, "severity": "major", "title": "b", "body": "y"}]
        placed, summary = self.run_finalize(fs, profile="quiet", verdict={"confirmed": [1, 2]})
        self.assertEqual([p["line"] for p in placed], [6])  # minor goes to the summary
        self.assertIn("Lower priority (1)", summary)
        placed, _ = self.run_finalize(fs, verdict={"confirmed": [2]})
        self.assertEqual([p["line"] for p in placed], [6])  # id 1 unconfirmed, dropped


if __name__ == "__main__":
    unittest.main()
