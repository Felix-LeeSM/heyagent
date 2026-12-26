import unittest

from review_gate import validate


class GateTest(unittest.TestCase):
    def setUp(self):
        self.sha = "a" * 40
        self.pr = dict(state="open", draft=False, head={"sha": self.sha},
                       base={"ref": "main"}, milestone={"number": 3},
                       changed_files=1, additions=10, deletions=0,
                       labels=[{"name": x} for x in
                               ("risk:high", "area:ci", "area:security", "type:chore", "review:approved")],
                       body="""## Summary
Change
## Linked Issue
Closes #44
## Acceptance Criteria
- [x] verified
## PR Size
- Size exception: none
## Test Plan
- [x] tested
## Review Notes
Independent review""")
        self.comments = [dict(author_association="OWNER", id=1, updated_at="01",
                              body="## heyagent Subagent Review\n\nDecision: approve\nHead: " + self.sha)]
        self.events = [dict(event="labeled", label={"name": "review:approved"}, created_at="02")]
        self.files = [dict(filename="scripts/ci/review_gate.py")]
        self.reviews = []

    def errors(self):
        return validate(self.pr, self.sha, self.files, self.comments, self.events, self.reviews)

    def test_valid(self):
        self.assertEqual(self.errors(), [])

    def test_reject(self):
        for change in (
            lambda: self.pr.update(draft=True),
            lambda: self.pr.update(base={"ref": "dev"}),
            lambda: self.pr.update(head={"sha": "b" * 40}),
            lambda: self.pr.update(milestone=None),
            lambda: self.pr.update(body=self.pr["body"] + "\n  - [ ] pending"),
            lambda: self.pr.update(additions=501),
            lambda: self.files.clear(),
            lambda: self.comments.clear(),
            lambda: self.comments[0].update(author_association="NONE"),
            lambda: self.comments[0].update(updated_at="03"),
            lambda: self.comments[0].update(body=self.comments[0]["body"] + "a"),
            lambda: self.comments.append(dict(self.comments[0], id=2, body=self.comments[0]["body"].replace("approve", "changes-requested"))),
            lambda: self.events.clear(),
            lambda: self.pr["labels"].append({"name": "review:changes-requested"}),
            lambda: self.pr["labels"].pop(),
            lambda: self.pr["labels"][0].update(name="risk:low"),
            lambda: self.reviews.append(dict(user={"id": 1}, state="CHANGES_REQUESTED")),
        ):
            with self.subTest(change=change):
                self.setUp()
                change()
                self.assertTrue(self.errors())

    def test_web_ui_verification(self):
        for entry in (
            dict(filename="web/src/routes/+page.svelte"),
            dict(filename="docs/moved.md", previous_filename="web/src/old.svelte"),
        ):
            with self.subTest(entry=entry):
                self.setUp()
                self.files.append(entry)
                self.pr["changed_files"] = len(self.files)
                self.pr["labels"].append({"name": "area:web"})
                if entry["filename"].startswith("docs/"):
                    self.pr["labels"].append({"name": "area:docs"})
                self.assertTrue(self.errors())
                base = self.comments[0]["body"]
                for bad in ("", "none", "n/a", "없음", "-"):
                    self.comments[0]["body"] = base + f"\n\nUI Verification: {bad}"
                    self.assertTrue(self.errors())
                self.comments[0]["body"] = (
                    base
                    + "\n\nUI Verification: checked prototype parity"
                    + "\nUI Verification: none"
                )
                self.assertTrue(self.errors())
                self.comments[0]["body"] = (
                    base
                    + "\n\nUI Verification: checked prototype parity, marginTop >= 8px, 360px/1280px"
                )
                self.assertEqual(self.errors(), [])


if __name__ == "__main__":
    unittest.main()
