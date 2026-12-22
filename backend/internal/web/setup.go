package web

import "strings"

// setup is what the connect page shows to install the lab tool: commands for a
// person, and one prompt that lets the learner's own Claude Code do the work.
type setup struct {
	Prompt  string
	Windows string
	Mac     string
	Linux   string
	System  string // the visitor's system: windows, mac or linux
}

// Running a command again updates the tool. The Mac and Linux ones move a new
// file into place, so that also works while the tool is running.
const (
	windowsInstall = `$bin = "$HOME\.local\bin"
$cpu = if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { "arm64" } else { "amd64" }
New-Item -ItemType Directory -Force $bin | Out-Null
curl.exe -f -L -o "$bin\fromscratch.exe" "{BASE}/download/fromscratch-windows-$cpu.exe"
$path = [string][Environment]::GetEnvironmentVariable("Path", "User")
if (($path -split ";") -notcontains $bin) { [Environment]::SetEnvironmentVariable("Path", "$bin;$path", "User") }`

	unixInstall = `case "$(uname -m)" in arm64|aarch64) cpu=arm64 ;; *) cpu=amd64 ;; esac
mkdir -p ~/.local/bin
curl -f -L -o ~/.local/bin/fromscratch.new "{BASE}/download/fromscratch-{OS}-$cpu" &&
  chmod +x ~/.local/bin/fromscratch.new &&
  mv ~/.local/bin/fromscratch.new ~/.local/bin/fromscratch
grep -qs '.local/bin' {RC} || echo 'export PATH="$HOME/.local/bin:$PATH"' >> {RC}`

	setupPrompt = `Set up the from-scratch learning tool on this computer for me. The site is {BASE} and I have an account there. Do the steps in order. Before each step, tell me in one short line what it does. If a step fails, stop and explain the problem in simple words.

1. Find out my system (Windows, Mac or Linux) and my processor (amd64 or arm64).
2. Download {BASE}/download/SHA256SUMS and the file for my system: {BASE}/download/fromscratch-<windows, darwin or linux>-<amd64 or arm64>, with .exe at the end on Windows. Compare the SHA-256 of the file with the list. If it is different, delete the file and stop.
3. Save it in the folder .local/bin inside my home folder, with the name fromscratch (fromscratch.exe on Windows). On Mac and Linux, make it executable. If that folder is not on my PATH, ask me first, then add it for my user only. Do not use administrator rights. Use the full path of the tool for the next steps, because this window does not know the new PATH yet.
4. Run "fromscratch version" to check that it starts.
5. Run "fromscratch whoami". If I am not signed in to {BASE}, run "fromscratch login --server {BASE}" in the background, show me the link and the code it prints, and wait until I have allowed it in my browser.
6. Run "fromscratch init" to make my study folder, from-scratch-learner in my home folder. If the folder is already there, run "fromscratch update-kit" on it instead. Never use --force.
7. Check whether git and docker are installed. Do not install them. On Windows, tell me that the study folder needs Git for Windows (https://git-scm.com/downloads/win) if it is missing. Tell me that labs with Linux commands need Docker (https://docs.docker.com/get-started/get-docker/) if it is missing.
8. End with this list of what I do myself: open a new terminal window, run "cd ~/from-scratch-learner" and then "claude", say yes to the questions about trust, leave with /exit, run "fromscratch agent" and keep that window open, then open {BASE}/plan.

My access key is saved in the settings file of the tool and in .mcp.json in the study folder. Never open or print these two files.`
)

func newSetup(base, userAgent string) setup {
	fill := func(s, os, rc string) string {
		return strings.NewReplacer("{BASE}", base, "{OS}", os, "{RC}", rc).Replace(s)
	}
	s := setup{
		Prompt:  fill(setupPrompt, "", ""),
		Windows: fill(windowsInstall, "", ""),
		Mac:     fill(unixInstall, "darwin", "~/.zshrc"),
		Linux:   fill(unixInstall, "linux", "~/.bashrc"),
		System:  "windows",
	}
	switch {
	case strings.Contains(userAgent, "Macintosh"):
		s.System = "mac"
	case strings.Contains(userAgent, "Linux") && !strings.Contains(userAgent, "Android"):
		s.System = "linux"
	}
	return s
}
