#!/usr/bin/env python3
"""Helpers for the Pi reviewer: number the diff, vet model JSON, post inline comments.

annotate <diff> <valid.json>   print the diff with new-file line numbers; save the commentable lines
candidates <dir>               print the pass-1 findings as JSON (exit 1 when there are none)
finalize <dir>                 merge pass 1, pass 2, lint and diff lines into findings.json and summary.md
post <dir>                     post inline comments and the summary (needs GH_TOKEN, REPO, PR_NUMBER, HEAD_SHA)
"""
import json, os, re, subprocess, sys

MARK = "<!-- pi-review -->"
SEV = {"high": 0, "medium": 1, "low": 2}
MAX_INLINE = 8


def parse_diff(text):
    """Return (annotated text, {path: set of new-file lines that appear in the diff})."""
    out, valid, path, new, prev = [], {}, None, 0, ""
    for raw in text.splitlines():
        if raw.startswith("diff --git"):
            path = None
        elif raw.startswith("+++ ") and prev.startswith("--- "):
            p = raw[4:]
            path = None if p == "/dev/null" else (p[2:] if p.startswith("b/") else p)
        elif raw.startswith("@@"):
            m = re.match(r"@@ -\d+(?:,\d+)? \+(\d+)", raw)
            new = int(m.group(1)) if m else 0
        elif path and raw[:1] in ("+", " "):
            valid.setdefault(path, set()).add(new)
            out.append(f"{new:>5} | {raw}")
            new += 1
            prev = raw
            continue
        elif path and raw.startswith("-"):
            out.append(f"      | {raw}")
            prev = raw
            continue
        out.append(raw)
        prev = raw
    return "\n".join(out) + "\n", valid


def extract_json(text):
    """First JSON object in text (models wrap it in fences or prose), or None."""
    text = re.sub(r"</?tool_call>", "", text or "")
    a, b = text.find("{"), text.rfind("}")
    if a < 0 or b <= a:
        return None
    try:
        return json.loads(text[a:b + 1])
    except ValueError:
        return None


def read(path):
    try:
        return open(path).read()
    except OSError:
        return ""


def redact(s):
    for k in ("PR_KEY", "BASE_URL"):
        v = os.environ.get(k, "")
        if len(v) >= 8:
            s = s.replace(v, "[redacted]")
    return s


def findings_of(data):
    items = data.get("findings") if isinstance(data, dict) else None
    return [f for f in (items or []) if isinstance(f, dict) and f.get("path") and f.get("body")]


def checks(lint):
    """[(name, passed, output)] from the '== name: PASS|FAIL ==' sections of lint.txt."""
    res = []
    for m in re.finditer(r"^== (.+?): (PASS|FAIL) ==\n(.*?)(?=^== |\Z)", lint, re.S | re.M):
        res.append((m.group(1), m.group(2) == "PASS", m.group(3).strip()))
    return res


def cmd_annotate(diff, valid_json):
    annotated, valid = parse_diff(read(diff))
    json.dump({p: sorted(v) for p, v in valid.items()}, open(valid_json, "w"))
    sys.stdout.write(annotated)


def cmd_candidates(d):
    fs = findings_of(extract_json(read(f"{d}/raw1.txt")))
    if not fs:
        sys.exit(1)
    print(json.dumps(fs))


def cmd_finalize(d):
    valid = json.loads(read(f"{d}/valid.json") or "{}")
    data = extract_json(read(f"{d}/raw1.txt"))
    verdict = extract_json(read(f"{d}/raw2.txt"))
    lint = checks(read(f"{d}/lint.txt"))
    fs = findings_of(data)
    confirmed = None
    if verdict and isinstance(verdict.get("confirmed"), list):
        confirmed = set(verdict["confirmed"])
    kept = [f for f in fs if confirmed is None or f.get("id") in confirmed]
    kept.sort(key=lambda f: SEV.get(str(f.get("severity")).lower(), 3))
    placed, loose = [], []
    for f in kept:
        sev, title = str(f.get("severity", "low")).lower(), str(f.get("title", "Issue"))
        body = f"{MARK}\n**{sev}: {title}**\n\n{f['body']}"
        ok = isinstance(f.get("line"), int) and f["line"] in valid.get(f["path"], [])
        sug = f.get("suggestion")
        if ok and isinstance(sug, str) and sug.strip():
            body += f"\n\n```suggestion\n{sug.rstrip(chr(10))}\n```"
        if ok and len(placed) < MAX_INLINE:
            placed.append({"path": f["path"], "line": f["line"], "body": redact(body)})
        else:
            loose.append(f"- `{f['path']}:{f.get('line')}` **{sev}: {title}**. {f['body']}")
    if data is None:  # model ignored the JSON contract: keep its text rather than lose it
        text = re.sub(r"</?tool_call>", "", read(f"{d}/raw1.txt")).strip()
        summary = text or "No review text returned."
    else:
        summary = str(data.get("summary") or "").strip()
    parts = [summary]
    if data is not None:
        n = f"{len(placed)} inline, {len(loose)} listed below"
        note = "" if confirmed is not None else " Verification pass did not run; findings are unverified."
        dropped = f" {len(fs) - len(kept)} dropped as unconfirmed." if confirmed is not None and len(fs) > len(kept) else ""
        parts.append(f"**Findings:** {n}.{dropped}{note}" if kept else f"**Findings:** none.{dropped}{note}")
    if loose:
        parts.append("**Not on a changed line:**\n" + "\n".join(loose))
    if lint:
        status = ", ".join(f"{n} {'ok' if p else 'FAILED'}" for n, p, _ in lint)
        fails = "\n\n".join(f"**{n}**\n```\n{o[:3000]}\n```" for n, p, o in lint if not p)
        parts.append(f"**Static checks:** {status}." + (f"\n\n{fails}" if fails else ""))
    json.dump(placed, open(f"{d}/findings.json", "w"))
    open(f"{d}/summary.md", "w").write(redact("\n\n".join(p for p in parts if p)) + "\n")


def gh(*args, check=True):
    r = subprocess.run(["gh", *args], capture_output=True, text=True)
    if check and r.returncode:
        sys.exit(f"gh {' '.join(args[:3])} failed: {r.stderr.strip()[:300]}")
    return r


def cmd_post(d):
    repo, pr, sha = os.environ["REPO"], os.environ["PR_NUMBER"], os.environ["HEAD_SHA"]
    placed = json.loads(read(f"{d}/findings.json") or "[]")
    summary = read(f"{d}/summary.md")
    # Replace our previous inline comments only. PR-Agent shares this bot user, so match the marker.
    old = gh("api", f"repos/{repo}/pulls/{pr}/comments", "--paginate", "--jq",
             f'.[] | select(.body | startswith("{MARK}")) | .id').stdout.split()
    for cid in old:
        gh("api", "-X", "DELETE", f"repos/{repo}/pulls/comments/{cid}", check=False)
    failed = []
    for f in placed:
        r = gh("api", f"repos/{repo}/pulls/{pr}/comments", "-f", f"body={f['body']}", "-f", f"commit_id={sha}",
               "-f", f"path={f['path']}", "-F", f"line={f['line']}", "-f", "side=RIGHT", check=False)
        if r.returncode:
            failed.append(f)
    if failed:
        summary += "\n**Could not place inline:**\n" + "\n".join(
            f"- `{f['path']}:{f['line']}` {f['body'].split(chr(10), 3)[-1][:400]}" for f in failed) + "\n"
    body = f"{MARK}\n### Pi review\n\n{summary}\n<sub>Commit {sha[:7]}. Read-only agent review; verify before acting.</sub>"
    cid = gh("api", f"repos/{repo}/issues/{pr}/comments", "--paginate", "--jq",
             f'.[] | select(.body | startswith("{MARK}")) | .id').stdout.split()
    if cid:
        gh("api", "-X", "PATCH", f"repos/{repo}/issues/comments/{cid[0]}", "-f", f"body={body}")
    else:
        gh("api", f"repos/{repo}/issues/{pr}/comments", "-f", f"body={body}")


if __name__ == "__main__":
    {"annotate": cmd_annotate, "candidates": cmd_candidates, "finalize": cmd_finalize, "post": cmd_post}[sys.argv[1]](*sys.argv[2:])
