#include <iostream>
#include <string>
using namespace std;

int blocks = 0;
int* take(int n) { blocks++; return new int[n]; }
void giveBack(int* p) { blocks--; delete[] p; }

class Playlist {
    int cap = 2;
    int count = 0;
    int* songs;

public:
    Playlist() : songs(take(2)) {}

    ~Playlist() { giveBack(songs); }

    Playlist(const Playlist& o) : cap(o.cap), count(o.count), songs(take(o.cap)) {
        for (int i = 0; i < count; i++) songs[i] = o.songs[i];
    }

    Playlist& operator=(const Playlist& o) {
        if (this == &o) return *this;
        int* fresh = take(o.cap);
        for (int i = 0; i < o.count; i++) fresh[i] = o.songs[i];
        giveBack(songs);
        songs = fresh;
        cap = o.cap;
        count = o.count;
        return *this;
    }

    void add(int song) {
        if (count == cap) {
            int* bigger = take(cap * 2);
            for (int i = 0; i < count; i++) bigger[i] = songs[i];
            giveBack(songs);
            songs = bigger;
            cap *= 2;
        }
        songs[count++] = song;
    }

    void print(string label) const {
        cout << label << ":";
        if (count == 0) cout << " empty";
        for (int i = 0; i < count; i++) cout << " " << songs[i];
        cout << "\n";
    }
};

void work() {
    Playlist a, b;
    int q;
    cin >> q;
    while (q--) {
        string cmd;
        cin >> cmd;
        if (cmd == "add") {
            char who;
            int n;
            cin >> who >> n;
            (who == 'A' ? a : b).add(n);
        } else if (cmd == "assign") {
            a = b;
        } else if (cmd == "self") {
            Playlist& same = a;
            a = same;
        } else if (cmd == "clone") {
            int n;
            cin >> n;
            Playlist c = a;
            c.add(n);
            c.print("clone");
        } else {
            a.print("A");
            b.print("B");
        }
    }
}

int main() {
    work();
    cout << "blocks left: " << blocks << "\n";
}
