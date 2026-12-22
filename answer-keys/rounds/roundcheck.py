#!/usr/bin/env python3
"""roundcheck: checker helper for Interview rounds labs (written to /usr/local/bin/roundcheck by setup).
  roundcheck num FILE KEY MIN MAX        KEY=value line in FILE, value (number) within [MIN, MAX]
  roundcheck eq FILE KEY VALUE           KEY=value line in FILE, value equals VALUE (case-insensitive)
  roundcheck has FILE TEXT...            FILE contains every TEXT (case-insensitive)
  roundcheck sections FILE HEAD...       FILE has a markdown heading containing each HEAD, with text under it
  roundcheck order FILE HEAD...          those headings exist and appear in this order
  roundcheck words FILE HEAD MIN MAX     words under the heading containing HEAD ("-" = whole file) within [MIN, MAX]
  roundcheck count FILE HEAD REGEX MIN   at least MIN matches of REGEX (case-insensitive) under HEAD ("-" = whole file)
  roundcheck io DIR TIMEOUT CMD...       for every DIR/*.in, run CMD with it as stdin; output must equal DIR/*.out
  roundcheck test TESTFILE PREFIX        run every test_PREFIX* function in TESTFILE (code under test in /lab)
Exit 0 = pass. Prints the reason on failure."""
import glob, importlib.util, os, re, signal, subprocess, sys, traceback


def fail(msg):
    print("FAIL: " + msg)
    sys.exit(1)


def read(path):
    if not os.path.isfile(path):
        fail(path + " does not exist yet")
    return open(path, encoding="utf-8", errors="replace").read()


def heads(text):
    parts = re.split(r"^#{1,6}\s+(.*)$", text, flags=re.M)
    return [(parts[i].strip().lower(), parts[i + 1].strip()) for i in range(1, len(parts) - 1, 2)]


def match(hs, head):
    """Indexes of headings for HEAD: those that start with it (after numbers/symbols) win over substring hits."""
    h = head.lower()
    start = [i for i, (k, b) in enumerate(hs) if re.sub(r"^[^a-z]+", "", k).startswith(h)]
    return start or [i for i, (k, b) in enumerate(hs) if h in k]


def under(path, head):
    text = read(path)
    if head == "-":
        return text
    hs = heads(text)
    hit = [hs[i][1] for i in match(hs, head)]
    if not hit:
        fail("%s has no heading with '%s'" % (path, head))
    return "\n".join(hit)


def value(path, key):
    m = re.search(r"^\s*" + re.escape(key) + r"\s*=\s*(.*?)\s*$", read(path), re.M)
    if not m:
        fail("no line '%s=...' in %s" % (key, path))
    return m.group(1).strip().strip("\"'")


def main(a):
    if not a:
        fail(__doc__)
    cmd = a[0]
    if cmd == "num":
        path, key, lo, hi = a[1], a[2], float(a[3]), float(a[4])
        raw = value(path, key)
        try:
            v = float(raw.replace("_", "").replace(",", ""))
        except ValueError:
            fail("%s is not a number: %s" % (key, raw))
        if not lo <= v <= hi:
            fail("%s=%g is outside the expected range" % (key, v))
    elif cmd == "eq":
        path, key, want = a[1], a[2], a[3]
        got = value(path, key)
        if got.lower() != want.lower():
            fail("%s=%s is not the expected answer" % (key, got))
    elif cmd == "has":
        text = read(a[1]).lower()
        for t in a[2:]:
            if t.lower() not in text:
                fail("%s does not mention '%s'" % (a[1], t))
    elif cmd in ("sections", "order"):
        hs = heads(read(a[1]))
        pos = []
        for h in a[2:]:
            idx = match(hs, h)
            if not idx:
                fail("%s has no heading with '%s'" % (a[1], h))
            if not any(hs[i][1] for i in idx):
                fail("heading '%s' in %s is empty" % (h, a[1]))
            pos.append((idx[0], h))
        if cmd == "order":
            for (p1, h1), (p2, h2) in zip(pos, pos[1:]):
                if p2 <= p1:
                    fail("in %s, '%s' must come after '%s'" % (a[1], h2, h1))
    elif cmd == "words":
        n = len(re.findall(r"[A-Za-z0-9][A-Za-z0-9'%.,-]*", under(a[1], a[2])))
        lo, hi = int(a[3]), int(a[4])
        if not lo <= n <= hi:
            fail("'%s' in %s has %d words, expected %d to %d" % (a[2], a[1], n, lo, hi))
    elif cmd == "count":
        n = len(re.findall(a[3], under(a[1], a[2]), re.I | re.M))
        if n < int(a[4]):
            fail("'%s' in %s: found %d match(es) of %s, need at least %s" % (a[2], a[1], n, a[3], a[4]))
    elif cmd == "io":
        d, limit, run = a[1], float(a[2]), a[3:]
        ins = sorted(glob.glob(os.path.join(d, "*.in")))
        if not ins:
            fail("no tests in " + d)
        for f in ins:
            name = os.path.basename(f)[:-3]
            try:
                r = subprocess.run(run, stdin=open(f), capture_output=True, text=True, timeout=limit)
            except subprocess.TimeoutExpired:
                fail("test %s: took longer than %gs (too slow)" % (name, limit))
            except OSError as e:
                fail("cannot run %s: %s" % (" ".join(run), e))
            want = open(f[:-3] + ".out").read().split()
            if r.returncode != 0:
                fail("test %s: program exited with code %d\n%s" % (name, r.returncode, r.stderr[-400:]))
            if r.stdout.split() != want:
                fail("test %s: wrong answer (expected %s, got %s)" % (name, " ".join(want)[:80], " ".join(r.stdout.split())[:80]))
            print("ok   " + name)
    elif cmd == "test":
        sys.path.insert(0, "/lab")
        os.chdir("/lab")
        spec = importlib.util.spec_from_file_location("labtests", a[1])
        mod = importlib.util.module_from_spec(spec)
        signal.signal(signal.SIGALRM, lambda *_: fail("timed out (infinite loop or a sleep?)"))
        signal.alarm(40)
        n = "import"
        try:
            spec.loader.exec_module(mod)
            names = sorted(x for x in dir(mod) if x.startswith("test_" + a[2]))
            if not names:
                fail("no tests named test_" + a[2])
            for n in names:
                getattr(mod, n)()
                print("ok   " + n)
        except SystemExit:
            raise
        except NotImplementedError:
            fail("not implemented yet (a function still raises NotImplementedError)")
        except AssertionError as e:
            fail("%s: %s" % (n, e or "assertion failed"))
        except Exception:
            fail("error in %s:\n%s" % (n, traceback.format_exc(limit=3)))
    else:
        fail("unknown command " + cmd)
    print("PASS")


if __name__ == "__main__":
    main(sys.argv[1:])
