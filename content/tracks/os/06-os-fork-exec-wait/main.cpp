// Lab: a mini job runner with fork, exec and waitpid
// Build: g++ -std=c++20 -O2 -Wall -pthread -o main main.cpp
// Run:   ./main < input.txt
// Only the PARENT prints, and only after waitpid. That keeps the output in a fixed order.
#include <csignal>
#include <cstdio>
#include <iostream>
#include <sstream>
#include <string>
#include <vector>
#include <sys/types.h>
#include <sys/wait.h>
#include <unistd.h>
using namespace std;

struct Job {
    string kind;          // "exit", "signal" or "run"
    int number = 0;       // exit code or signal number
    vector<string> argv;  // for "run": argv[0] is the program path, e.g. /bin/echo
};

// TODO 1: describe
// Turn a status filled in by waitpid into text:
//   child ended normally (WIFEXITED)       -> "exited with " + WEXITSTATUS(status)
//   child was killed (WIFSIGNALED)         -> "killed by signal " + WTERMSIG(status)
// Never read the raw number yourself: the macros pick the right bits.
string describe(int status) {
    // Your code here.
    return "TODO " + to_string(status);
}

// What the CHILD does after fork. It must never return to main (it would run the
// parent's loop a second time), so every path ends in _exit or a successful exec.
[[noreturn]] void childBody(const Job& job) {
    if (job.kind == "exit") {
        _exit(job.number);        // _exit, not exit: do not flush the parent's copied buffers
    }
    if (job.kind == "signal") {
        signal(job.number, SIG_DFL);
        raise(job.number);        // kill myself with this signal
        _exit(99);                // only reached if the signal did not kill us
    }
    // TODO 2: exec
    // job.kind == "run". Build a char* array from job.argv, ending with nullptr, and call
    //   execv(path, argv)
    // execv only returns if it FAILED (for example the file does not exist).
    // Then end the child with exit code 127, like a shell does for "command not found".
    // Your code here.
    _exit(127);
}

// TODO 3: runOne (how a shell runs one foreground command)
//   1. cout.flush() BEFORE fork. Otherwise text still in the parent's buffer is
//      printed after the child's output (or twice, if the child also flushes it).
//   2. pid = fork().  -1: perror("fork") and return -1.
//                     0: we are the child: call childBody(job).
//                    >0: we are the parent: waitpid(pid, &status, 0) and return status.
int runOne(const Job& job) {
    // Your code here.
    return 0;
}

// TODO 4: runBatch
// Start ALL children first (child i calls _exit(codes[i])), keeping their PIDs in order.
// Only then wait for each one with waitpid(pids[i], ...) in creation order and
// return the statuses in that order. Remember cout.flush() before the first fork.
vector<int> runBatch(const vector<int>& codes) {
    // Your code here.
    return {};
}

// TODO 5: countProcesses (the classic "n forks in a loop" question)
// Make a pipe. Call fork() n times in a loop: BOTH parent and child keep looping.
// Then EVERY process writes one byte into the pipe, reaps its own children
// (while (wait(nullptr) > 0) {}), and every process except the original calls _exit(0).
// The original closes its write end and counts the bytes it can read: that is the
// number of processes. Expected: 2^n.
int countProcesses(int n) {
    // Your code here.
    return 0;
}

// ---- Input and output below are done for you ----
int main() {
    // Fast I/O, as in many contest templates: cout gets its own buffer and is no longer
    // flushed before every read from cin. So YOU must flush cout before every fork.
    ios::sync_with_stdio(false);
    cin.tie(nullptr);
    string line;
    int jobNo = 0;
    while (getline(cin, line)) {
        istringstream in(line);
        string cmd;
        if (!(in >> cmd)) continue;
        jobNo++;
        if (cmd == "exit" || cmd == "signal") {
            Job j; j.kind = cmd; in >> j.number;
            int st = runOne(j);              // run first, print after: the child's output comes first
            cout << "job " << jobNo << ": " << describe(st) << "\n";
        } else if (cmd == "run") {
            Job j; j.kind = "run";
            string a;
            while (in >> a) j.argv.push_back(a);
            int st = runOne(j);
            cout << "job " << jobNo << ": " << describe(st) << "\n";
        } else if (cmd == "batch") {
            int k; in >> k;
            vector<int> codes(k);
            for (int& c : codes) in >> c;
            vector<int> st = runBatch(codes);
            for (size_t i = 0; i < st.size(); i++)
                cout << "job " << jobNo << ": child " << i + 1 << " " << describe(st[i]) << "\n";
        } else if (cmd == "count") {
            int n; in >> n;
            int p = countProcesses(n);
            cout << "job " << jobNo << ": " << n << " forks -> " << p << " processes\n";
        } else {
            cout << "job " << jobNo << ": unknown command " << cmd << "\n";
        }
    }
    return 0;
}
