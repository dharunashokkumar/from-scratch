#!/usr/bin/env python3
"""Flag "AI slop" UI patterns in ui/ templates and CSS.

Usage: python3 .claude/scripts/slop_check.py [paths...]   (default: ui/)
       --changed   only files changed per `git status --porcelain`
Exit 1 when any ERROR is found. Warnings need a reason in the PR, not a fix.
Rules: .claude/skills/ui-design/SKILL.md (sources: supercharge.design "60 signs of
AI slop in UI design", impeccable anti-patterns catalog, read 2026-12-21).
"""
import os, re, subprocess, sys

EXT = (".css", ".html", ".tmpl", ".gohtml", ".tpl", ".svg")
ALLOWED_EMOJI = {"\U0001F4A1", "\U0001F3E0", "\U0001F3AC"}  # lesson markers 💡 🏠 🎬

PURPLE = r"(#(a855f7|9333ea|8b5cf6|7c3aed|6d28d9|6366f1|4f46e5|818cf8|c084fc|d946ef|ec4899)|\b(purple|violet|indigo|fuchsia)\b)"
RULES = [
    # (level, name, regex, file kinds: c=css-ish (also <style>), t=template text)
    ("ERROR", "gradient text", r"background-clip\s*:\s*text|-webkit-text-fill-color\s*:\s*transparent", "c"),
    ("ERROR", "purple/indigo gradient", r"(linear|radial|conic)-gradient\([^;]*" + PURPLE, "c"),
    ("ERROR", "bouncy easing", r"cubic-bezier\(\s*[\d.]+\s*,\s*-[\d.]+|cubic-bezier\([^)]*,\s*1\.[1-9]", "c"),
    ("ERROR", "neon glow", r"(box|text)-shadow\s*:[^;]*0\s+0\s+\d{2,}px[^;]*(#(0ff|00ffff|22d3ee|06b6d4|a855f7|8b5cf6|f0f)|cyan|magenta)", "c"),
    ("ERROR", "buzzword copy", r"\b(unlock (your|the)|elevate your|seamless(ly)?|supercharge|revolutioni[sz]e|unleash|empower(ing)? you|cutting-edge|game[- ]changer|next-level|harness the power|in today'?s fast-paced|take .{1,20} to the next level|effortless(ly)?|world-class|best-in-class)\b", "t"),
    ("ERROR", "fake social proof", r"trusted by \d|\b\d{1,3}(,\d{3})+\+ (users|learners|developers)|\u2605{4,}", "t"),
    ("WARN", "any gradient", r"(linear|radial|conic)-gradient\(", "c"),
    ("WARN", "glassmorphism", r"backdrop-filter\s*:\s*blur", "c"),
    ("WARN", "thick one-side accent border", r"border-left\s*:\s*[3-9]px\s+solid", "c"),
    ("WARN", "default font as the identity", r"font-family\s*:\s*['\"]?(Inter|Roboto|Poppins|Montserrat|Open Sans|Instrument Sans|Space Grotesk)\b", "c"),
    ("WARN", "centered body text", r"(body|main|p|article)\s*\{[^}]*text-align\s*:\s*center", "c"),
    ("WARN", "all-caps eyebrow labels", r"text-transform\s*:\s*uppercase", "c"),
    ("WARN", "animating layout props", r"transition\s*:[^;]*\b(width|height|padding|margin|top|left)\b", "c"),
    ("WARN", "generic card shadow", r"box-shadow\s*:\s*0\s+4px\s+6px\s+rgba\(\s*0\s*,\s*0\s*,\s*0\s*,\s*0?\.1\s*\)", "c"),
    ("WARN", "em dash in copy", "\u2014", "t"),
    ("WARN", "\"not X, it's Y\" copy", r"\bnot (just )?[^.,]{1,30}, (it'?s|but) ", "t"),
]

def changed_files(root):
    try:
        out = subprocess.run(["git", "-C", root, "status", "--porcelain"], capture_output=True, text=True, timeout=10).stdout
    except Exception:
        return None
    return [os.path.join(root, ln[3:].split(" -> ")[-1]) for ln in out.splitlines() if ln[3:].startswith("ui/")]

def files(paths):
    for p in paths:
        if os.path.isfile(p):
            yield p
        for dp, _, fs in os.walk(p):
            for f in fs:
                if f.endswith(EXT):
                    yield os.path.join(dp, f)

def check(path):
    text = open(path, encoding="utf-8", errors="replace").read()
    is_css = path.endswith(".css")
    css = text if is_css else "\n".join(re.findall(r"<style[^>]*>(.*?)</style>", text, re.S | re.I)) + \
          "\n".join(re.findall(r'style="([^"]*)"', text))
    tmpl = "" if is_css else re.sub(r"<style.*?</style>|<script.*?</script>|\{\{.*?\}\}", " ", text, flags=re.S | re.I)
    found = []
    for level, name, rx, kind in RULES:
        src = css if kind == "c" else re.sub(r"<[^>]+>", " ", tmpl)
        m = re.search(rx, src, re.I)
        if m:
            found.append((level, name, m.group(0)[:60]))
    if not is_css:
        emo = [c for c in tmpl if (0x1F300 <= ord(c) <= 0x1FAFF or 0x2600 <= ord(c) <= 0x27BF) and c not in ALLOWED_EMOJI]
        if emo:
            found.append(("ERROR", "emoji used as icons/decoration", "".join(sorted(set(emo)))[:20]))
        if len(re.findall(r'class="[^"]*\bbtn-primary\b', text)) > 1:
            found.append(("WARN", "more than one primary button in a template", "btn-primary"))
        if len(re.findall(r'class="[^"]*\bcard\b', text)) > 6:
            found.append(("WARN", "cards everywhere (>6 in one template)", "card"))
        if re.search(r'class="[^"]*\bcard\b[^>]*>(?:(?!</div>).)*class="[^"]*\bcard\b', text, re.S):
            found.append(("WARN", "nested cards", "card > card"))
    return found

def main(argv):
    root = os.getcwd()
    args = [a for a in argv if not a.startswith("--")]
    if "--changed" in argv:
        targets = changed_files(root)
        if targets is None:
            targets = [os.path.join(root, "ui")]
    else:
        targets = args or [os.path.join(root, "ui")]
    errors = warns = 0
    seen = False
    for f in files(targets):
        seen = True
        for level, name, snippet in check(f):
            rel = os.path.relpath(f, root)
            print(f"{rel}: {level.lower()}: {name} ({snippet!r})")
            errors += level == "ERROR"
            warns += level == "WARN"
    if not seen:
        print("slop check: no ui files")
        return 0
    print(f"slop check: {errors} error(s), {warns} warning(s)")
    return 1 if errors else 0

if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
