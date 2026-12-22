import re,sys
for p in sys.argv[1:]:
    t=open(p).read()
    for sec in ["Understand it simply","Learn"]:
        m=re.search(r"^## [^\n]*"+sec+r"[^\n]*\n(.*?)(?=^## )",t,re.M|re.S)
        print(p.split('/')[-2],sec,len(m.group(1).split()))
