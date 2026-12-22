#!/usr/bin/env python3
"""Usage: run_lab.py <lesson_dir> <solution.cpp>
Compiles the solution and the lesson's starter, runs every test in lab.yaml.
PASS requires: solution passes all tests; starter compiles; starter fails >=1 test
(unless lab.yaml has starter_passes: true)."""
import sys, os, subprocess, tempfile, yaml, shutil

def norm(s):
    lines = [l.rstrip() for l in s.replace('\r\n', '\n').split('\n')]
    while lines and lines[-1] == '':
        lines.pop()
    return '\n'.join(lines)

def compile_cpp(src, out):
    r = subprocess.run(['g++', '-std=c++20', '-O2', '-Wall', '-Wextra', '-pthread', '-o', out, src],
                       capture_output=True, text=True, timeout=120)
    return r.returncode, r.stderr

def run_tests(binary, tests):
    fails = []
    for i, t in enumerate(tests):
        name = t.get('name', f'test{i+1}')
        try:
            r = subprocess.run([binary], input=str(t.get('input', '')), capture_output=True,
                               text=True, timeout=10)
            got = r.stdout
        except subprocess.TimeoutExpired:
            got = '<TIMEOUT>'
        if norm(got) != norm(str(t['expected'])):
            fails.append((name, norm(str(t['expected'])), norm(got)))
    return fails

def main():
    lesson, sol = sys.argv[1], sys.argv[2]
    lab = yaml.safe_load(open(os.path.join(lesson, 'lab.yaml')))
    tests = lab.get('tests') or []
    ok = True
    if lab.get('kind') != 'cpp':
        print('lab kind is not cpp'); sys.exit(1)
    if len(tests) < 5:
        print(f'FAIL: only {len(tests)} tests (need 5+)'); ok = False
    d = tempfile.mkdtemp()
    rc, err = compile_cpp(sol, os.path.join(d, 'sol'))
    if rc != 0:
        print('FAIL: solution does not compile\n' + err); sys.exit(1)
    if err.strip():
        print('WARN solution warnings:\n' + err)
    fails = run_tests(os.path.join(d, 'sol'), tests)
    for n, e, g in fails:
        ok = False
        print(f'FAIL solution test "{n}"\n--- expected\n{e}\n--- got\n{g}')
    starter = os.path.join(lesson, lab.get('starter', 'main.cpp'))
    rc, err = compile_cpp(starter, os.path.join(d, 'starter'))
    if rc != 0:
        ok = False; print('FAIL: starter does not compile\n' + err)
    else:
        if err.strip():
            print('WARN starter warnings (unused params etc. are fine):\n' + err[:1500])
        sf = run_tests(os.path.join(d, 'starter'), tests)
        if not sf and not lab.get('starter_passes'):
            ok = False; print('FAIL: starter already passes every test')
    shutil.rmtree(d, ignore_errors=True)
    print(('PASS ' if ok else 'FAIL ') + f'{lesson}: {len(tests)} tests')
    sys.exit(0 if ok else 1)

main()
