import yaml,sys,subprocess
lab=yaml.safe_load(open(sys.argv[1])); i=int(sys.argv[3]); what=sys.argv[4]
code=lab['steps'][i-1][what] if i>0 else lab['setup']
r=subprocess.run(["docker","exec","-w","/lab",sys.argv[2],"bash","-c","umask 022; "+code],capture_output=True,text=True)
print(r.stdout[-3000:],r.stderr[-3000:],"RC=",r.returncode)
