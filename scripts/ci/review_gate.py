"""Validate live PR metadata. Never import or execute code from the reviewed head."""
import argparse
import json
import re
import subprocess
import sys


POLICY = [
    (".github/", "github", "low"),
    ((".github/workflows/", "scripts/ci/"), "ci", "medium"),
    (("scripts/ci/review_gate.py", "scripts/ci/test_review_gate.py",
      ".github/workflows/review-gate.yml", ".agents/skills/pr-review/",
      "scripts/merge.sh"), "security", "high"),
    (("internal/auth/", "internal/memory/"), "security", "medium"),
    (("internal/analysis/", "internal/world/", "internal/letters/", "internal/memory/",
      "internal/budget/", "internal/genai/", "internal/persona/"), "analysis", "medium"),
    (("internal/photos/", "internal/db/"), "storage", "medium"),
    (("cmd/", "internal/httpapi/"), "api", "low"),
    (("Dockerfile", "deploy/", "scripts/image.sh", "scripts/publish.sh",
      "scripts/check-release.sh"), "deploy", "medium"),
    ("docs/", "docs", "low"),
    ("web/", "web", "low"),
]
RISK = ["low", "medium", "high"]
LINK = r"(?im)^\s*(?:Closes|Fixes|Resolves) #([1-9][0-9]*)\s*$"


def validate(pr, sha, files, comments, events, reviews):
    errors = []

    def require(ok, message):
        if not ok:
            errors.append(message)

    require(pr["state"] == "open" and not pr["draft"], "PR must be open and ready")
    require(pr["base"]["ref"] == "main", "target main")
    require(pr["head"]["sha"] == sha, "head changed")
    require(pr["milestone"], "missing milestone")
    body = (pr.get("body") or "").replace("\r", "")
    require(re.search(LINK, body), "link an issue with Closes #n")
    for heading in ("Summary", "Linked Issue", "Acceptance Criteria", "PR Size", "Test Plan", "Review Notes"):
        require(re.search(r"(?m)^## " + heading + r"[ \t]*\n\s*(?!#)\S", body), "missing " + heading)
    require(not re.search(r"(?m)^\s*[-*+]\s+\[ \]", body), "unchecked item")
    labels = {x["name"] for x in pr["labels"]}
    for key, choices in [("type", ("feature", "bug", "docs", "chore")), ("risk", RISK),
                         ("review", ("approved",))]:
        values = [x.split(":", 1)[1] for x in labels if x.startswith(key + ":")]
        require(len(values) == 1 and values[0] in choices, "invalid or missing " + key + " label")
    require(any(x.startswith("area:") for x in labels), "missing area")
    require(len(files) == pr["changed_files"] > 0, "incomplete changed file list")
    needed = set()
    risk = 0
    for f in files:
        for path in (f["filename"], f.get("previous_filename", "")):
            for prefix, area, level in POLICY:
                if path.startswith(prefix):
                    needed.add("area:" + area)
                    risk = max(risk, RISK.index(level))
    require(needed <= labels, "missing labels " + ", ".join(sorted(needed - labels)))
    if len(files) > 10 or pr["additions"] + pr["deletions"] > 500:
        risk = 2
        reason = re.search(r"(?im)^- Size exception:[ \t]*(.*)$", body)
        require(reason and reason[1].strip().lower() not in ("", "none", "n/a", "없음", "-"),
                "explain size exception")
    require(any("risk:" + level in labels for level in RISK[risk:]), "insufficient risk")
    decisions = {}
    for review in reviews:
        if review["state"] in ("APPROVED", "CHANGES_REQUESTED"):
            decisions[review["user"]["id"]] = review["state"]
    require("CHANGES_REQUESTED" not in decisions.values(), "outstanding change request")
    trusted = [c for c in comments if c["author_association"] in ("OWNER", "MEMBER", "COLLABORATOR")
               and (c.get("body") or "").strip().startswith("## heyagent Subagent Review")]
    if not trusted:
        return errors + ["missing independent review"]
    last = max(trusted, key=lambda c: c["id"])
    lines = [line.strip() for line in last["body"].strip().splitlines() if line.strip()]
    require(lines[:3] == ["## heyagent Subagent Review", "Decision: approve", "Head: " + sha]
            and not any(x.startswith(("Decision:", "Head:")) for x in lines[3:]),
            "latest trusted review must approve this exact head")
    times = [e["created_at"] for e in events if e["event"] == "labeled"
             and e["label"]["name"] == "review:approved"]
    require(times and max(times) > last["updated_at"], "reapply review:approved after the review")
    web_changed = any(
        (f["filename"] or "").startswith("web/") or (f.get("previous_filename") or "").startswith("web/")
        for f in files
    )
    if web_changed:
        ui_lines = [line for line in lines[3:] if re.match(r"(?i)^UI Verification:", line)]
        if len(ui_lines) != 1:
            errors.append("require exactly one UI Verification line for web/ changes")
        else:
            value = re.sub(r"(?i)^UI Verification:[ \t]*", "", ui_lines[0]).strip()
            require(
                value.lower() not in ("", "none", "n/a", "없음", "-"),
                "missing UI Verification summary for web/ changes",
            )
    return errors


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("number", type=int)
    parser.add_argument("sha")
    args = parser.parse_args()
    if args.number <= 0 or not re.fullmatch("[0-9a-f]{40}", args.sha):
        sys.exit("invalid PR or SHA")

    def api(path, pages=False):
        cmd = ["gh", "api", "repos/{owner}/{repo}/" + path]
        if pages:
            cmd += ["--paginate", "--slurp"]
        result = json.loads(subprocess.check_output(cmd))
        return [x for page in result for x in page] if pages else result

    pull = f"pulls/{args.number}"
    issue = f"issues/{args.number}"
    pr = api(pull)
    errors = validate(pr, args.sha, *(api(path + "?per_page=100", True) for path in
                      (pull + "/files", issue + "/comments", issue + "/events", pull + "/reviews")))
    for number in re.findall(LINK, pr.get("body") or ""):
        linked = api("issues/" + number)
        if "pull_request" in linked or linked["state"] != "open" or (
            linked["milestone"] or {}).get("number") != (pr["milestone"] or {}).get("number"):
            errors.append("link an open issue in the PR milestone")
    if errors:
        sys.exit("\n".join(errors))
    if api(pull)["head"]["sha"] != args.sha:
        sys.exit("PR updated during review")
    print("Review gate passed for " + args.sha)


if __name__ == "__main__":
    main()
