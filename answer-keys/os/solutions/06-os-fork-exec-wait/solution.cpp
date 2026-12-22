// Reference solution: os-fork-exec-wait lab (mini job runner)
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
    vector<string> argv;  // for "run": argv[0] is the program path
};

string describe(int status) {
    if (WIFEXITED(status)) return "exited with " + to_string(WEXITSTATUS(status));
    if (WIFSIGNALED(status)) return "killed by signal " + to_string(WTERMSIG(status));
    return "unknown status";
}

[[noreturn]] void childBody(const Job& job) {
    if (job.kind == "exit") {
        _exit(job.number);
    }
    if (job.kind == "signal") {
        signal(job.number, SIG_DFL);
        raise(job.number);
        _exit(99);
    }
    vector<char*> args;
    for (const string& a : job.argv) args.push_back(const_cast<char*>(a.c_str()));
    args.push_back(nullptr);
    execv(args[0], args.data());
    _exit(127);
}

int runOne(const Job& job) {
    cout.flush();
    pid_t pid = fork();
    if (pid < 0) { perror("fork"); return -1; }
    if (pid == 0) childBody(job);
    int status = 0;
    waitpid(pid, &status, 0);
    return status;
}

vector<int> runBatch(const vector<int>& codes) {
    cout.flush();
    vector<pid_t> pids;
    for (int c : codes) {
        pid_t pid = fork();
        if (pid < 0) { perror("fork"); break; }
        if (pid == 0) _exit(c);
        pids.push_back(pid);
    }
    vector<int> statuses;
    for (pid_t p : pids) {
        int st = 0;
        waitpid(p, &st, 0);
        statuses.push_back(st);
    }
    return statuses;
}

int countProcesses(int n) {
    int fd[2];
    if (pipe(fd) != 0) return -1;
    pid_t original = getpid();
    cout.flush();
    for (int i = 0; i < n; i++) {
        if (fork() < 0) { perror("fork"); break; }
    }
    char b = 'x';
    if (write(fd[1], &b, 1) != 1) {}
    while (wait(nullptr) > 0) {}
    if (getpid() != original) _exit(0);
    close(fd[1]);
    int count = 0;
    char buf[64];
    ssize_t r;
    while ((r = read(fd[0], buf, sizeof buf)) > 0) count += (int)r;
    close(fd[0]);
    return count;
}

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
