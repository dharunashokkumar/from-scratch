#!/usr/bin/env python3
"""Usage: validate.py <lesson_dir> [...]  Checks structure against CONTRACT.md + DSA style."""
import sys, os, re, yaml, glob
SECTIONS = ['## Why it matters', '## Picture', '## 💡 Understand it simply', '## Learn', '## Do it', '## Check yourself', '## Interview angle']
KEYS = ['id', 'title', 'track', 'level', 'minutes', 'prerequisites', 'skills', 'interview_modes']
def check(d):
    errs = []
    base = os.path.basename(d.rstrip('/'))
    for f in ['lesson.md', 'diagram.d2', 'lab.yaml', 'quiz.yaml', 'interview.md']:
        if not os.path.exists(os.path.join(d, f)): errs.append(f'missing {f}')
    if errs: return errs
    txt = open(os.path.join(d, 'lesson.md')).read()
    m = re.match(r'^---\n(.*?)\n---\n(.*)$', txt, re.S)
    if not m: return ['lesson.md has no frontmatter']
    fm = yaml.safe_load(m.group(1)); body = m.group(2)
    for k in KEYS:
        if k not in fm: errs.append(f'frontmatter missing {k}')
    if fm.get('track') != 'dsa': errs.append('track must be dsa')
    lid = fm.get('id', '')
    if not re.fullmatch(r'dsa-[a-z0-9-]+', str(lid)): errs.append(f'bad id {lid}')
    if not re.fullmatch(r'\d\d-' + re.escape(str(lid)), base): errs.append(f'folder {base} != NN-{lid}')
    pos = [body.find(s + '\n') for s in SECTIONS]
    if -1 in pos: errs.append('missing section(s): ' + str([s for s, p in zip(SECTIONS, pos) if p == -1]))
    elif pos != sorted(pos): errs.append('sections out of order')
    us = re.search(r'## \U0001F4A1 Understand it simply\n(.*?)\n## Learn\n', body, re.S)
    if us:
        u = us.group(1)
        if '\U0001F3E0 Real-life picture' not in u: errs.append('Understand: missing house Real-life picture')
        if '\U0001F3AC' not in u: errs.append('Understand: missing clapper step-by-step trace')
        if u.count('```') < 4: errs.append('Understand: needs at least 2 code blocks (variants table + trace)')
        if len(u.split()) < 250: errs.append(f'Understand: only {len(u.split())} words')
        if not re.search(r'stop', u, re.I): errs.append('Understand: trace should show the round where the loop stops')
    lw = re.search(r'## Learn\n(.*?)\n## Do it\n', body, re.S)
    if lw and len(lw.group(1).split()) < 800: errs.append(f'Learn only {len(lw.group(1).split())} words (need 800+)')
    if '![diagram](diagram.d2)' not in body: errs.append('Picture must embed ![diagram](diagram.d2)')
    for emb in re.findall(r'!\[[^\]]*\]\(([^)]+\.d2)\)', body):
        if not os.path.exists(os.path.join(d, emb)): errs.append(f'embedded {emb} missing')
    lab = yaml.safe_load(open(os.path.join(d, 'lab.yaml')))
    for k in ['id', 'kind', 'env', 'starter', 'steps', 'tests']:
        if k not in lab: errs.append(f'lab.yaml missing {k}')
    if lab.get('id') != f'{lid}-lab': errs.append('lab id must be <lesson-id>-lab')
    if not os.path.exists(os.path.join(d, str(lab.get('starter', 'main.cpp')))): errs.append('starter file missing')
    for t in lab.get('tests') or []:
        if 'input' not in t or 'expected' not in t: errs.append('test without input/expected')
    q = yaml.safe_load(open(os.path.join(d, 'quiz.yaml')))
    qs = q.get('questions') or []
    if not 5 <= len(qs) <= 8: errs.append(f'quiz has {len(qs)} questions (need 5-8)')
    for i, x in enumerate(qs):
        t = x.get('type')
        if t not in ('mcq', 'short', 'order'): errs.append(f'quiz q{i+1} bad type')
        if 'q' not in x or 'answer' not in x or 'explain' not in x: errs.append(f'quiz q{i+1} missing q/answer/explain')
        if t == 'mcq':
            if not isinstance(x.get('answer'), int) or not 0 <= x['answer'] < len(x.get('options', [])): errs.append(f'quiz q{i+1} mcq answer index invalid')
        if t == 'order':
            a = x.get('answer')
            if sorted(a or []) != list(range(len(x.get('options', [])))): errs.append(f'quiz q{i+1} order answer must be a permutation of option indices')
    iv = open(os.path.join(d, 'interview.md')).read()
    blocks = re.split(r'^### Q:', iv, flags=re.M)[1:]
    if not 4 <= len(blocks) <= 6: errs.append(f'interview has {len(blocks)} questions (need 4-6)')
    modes = []
    for i, b in enumerate(blocks):
        mm = re.search(r'^\*\*Mode:\*\* (no-ai|ai-pair)\s*$', b, re.M)
        if not mm: errs.append(f'interview q{i+1} missing **Mode:** no-ai|ai-pair')
        else: modes.append(mm.group(1))
        if '**Follow-ups:**' not in b: errs.append(f'interview q{i+1} missing **Follow-ups:**')
    if 'ai-pair' not in modes: errs.append('need at least one ai-pair interview question')
    if 'no-ai' not in modes: errs.append('need at least one no-ai interview question')
    for f in glob.glob(os.path.join(d, '*')):
        if f.endswith(('.md', '.yaml', '.d2', '.cpp')):
            s = open(f).read()
            if '\u2014' in s: errs.append(f'{os.path.basename(f)} contains an em dash')
    return errs
bad = 0
for d in sys.argv[1:]:
    e = check(d)
    print(('OK   ' if not e else 'FAIL ') + d + ''.join('\n    - ' + x for x in e))
    bad += bool(e)
sys.exit(1 if bad else 0)
