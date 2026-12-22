#!/usr/bin/env python3
"""labcheck: checker helper for System design labs (written to /usr/local/bin/labcheck by setup).
  labcheck num FILE KEY MIN MAX     KEY=value line in FILE, value (number) within [MIN, MAX]
  labcheck has FILE TEXT...         FILE contains every TEXT (case-insensitive)
  labcheck sections FILE HEAD...    FILE has a markdown heading containing each HEAD, with text under it
  labcheck test TESTFILE PREFIX     run every test_PREFIX* function in TESTFILE (code under test in /lab)
Exit 0 = pass. Prints the reason on failure."""
import importlib.util, os, re, signal, sys, traceback

def fail(msg):
    print("FAIL: " + msg); sys.exit(1)

def read(path):
    if not os.path.isfile(path):
        fail(path + " does not exist yet")
    return open(path, encoding="utf-8", errors="replace").read()

def main(a):
    if not a:
        fail(__doc__)
    cmd = a[0]
    if cmd == "num":
        path, key, lo, hi = a[1], a[2], float(a[3]), float(a[4])
        m = re.search(r"^\s*" + re.escape(key) + r"\s*=\s*([-+0-9.eE_,]+)", read(path), re.M)
        if not m:
            fail("no line '%s=<number>' in %s" % (key, path))
        try:
            v = float(m.group(1).replace("_", "").replace(",", ""))
        except ValueError:
            fail("%s is not a number: %s" % (key, m.group(1)))
        if not lo <= v <= hi:
            fail("%s=%g is outside the expected range" % (key, v))
    elif cmd == "has":
        text = read(a[1]).lower()
        for t in a[2:]:
            if t.lower() not in text:
                fail("%s does not mention '%s'" % (a[1], t))
    elif cmd == "sections":
        text = read(a[1])
        parts = re.split(r"^#{1,6}\s+(.*)$", text, flags=re.M)
        heads = {parts[i].strip().lower(): parts[i + 1].strip() for i in range(1, len(parts) - 1, 2)}
        for h in a[2:]:
            hit = [b for k, b in heads.items() if h.lower() in k]
            if not hit:
                fail("%s has no heading with '%s'" % (a[1], h))
            if not any(hit):
                fail("heading '%s' in %s is empty" % (h, a[1]))
    elif cmd == "test":
        sys.path.insert(0, "/lab"); os.chdir("/lab")
        spec = importlib.util.spec_from_file_location("labtests", a[1])
        mod = importlib.util.module_from_spec(spec)
        signal.signal(signal.SIGALRM, lambda *_: fail("timed out (infinite loop or a sleep?)"))
        signal.alarm(40)
        try:
            spec.loader.exec_module(mod)
            names = sorted(n for n in dir(mod) if n.startswith("test_" + a[2]))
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
            fail("%s: %s" % (n if 'n' in dir() else "import", e or "assertion failed"))
        except Exception:
            fail("error:\n" + traceback.format_exc(limit=3))
    else:
        fail("unknown command " + cmd)
    print("PASS")

if __name__ == "__main__":
    main(sys.argv[1:])
