#!/usr/bin/env python3
"""gen_tests.py <binary> <tests.txt> -> prints a YAML 'tests:' section.
tests.txt: blocks separated by lines '=== <name>'; block body is the input."""
import sys, subprocess

def block(text, indent):
    pad = ' ' * indent
    return '\n'.join(pad + l if l else '' for l in text.rstrip('\n').split('\n'))

binary, path = sys.argv[1], sys.argv[2]
cases, name, buf = [], None, []
for line in open(path).read().split('\n'):
    if line.startswith('=== '):
        if name is not None:
            cases.append((name, '\n'.join(buf).strip('\n') + '\n'))
        name, buf = line[4:].strip(), []
    else:
        buf.append(line)
if name is not None:
    cases.append((name, '\n'.join(buf).strip('\n') + '\n'))
print('tests:')
for name, inp in cases:
    out = subprocess.run([binary], input=inp, capture_output=True, text=True, timeout=10).stdout
    print(f'  - name: "{name}"')
    print('    input: |')
    print(block(inp, 6))
    print('    expected: |')
    print(block(out, 6))
