// Lab: Two playlists. Fill in every TODO. The rest is ready.
#include <iostream>
#include <string>
using namespace std;

int blocks = 0;  // how many arrays are taken right now
int* take(int n) { blocks++; return new int[n]; }
void giveBack(int* p) { blocks--; delete[] p; }

class Playlist {
    int cap = 2;
    int count = 0;
    int* songs;

public:
    Playlist() : songs(take(2)) {}

    // TODO 1: the destructor gives the array back.

    // TODO 2: this copy constructor shares nothing, but it also copies nothing.
    // Make a new array of size o.cap and copy every song.
    Playlist(const Playlist& o) : songs(take(2)) { (void)o; }

    // TODO 3: replace the content of this list by a deep copy of o.
    Playlist& operator=(const Playlist& o) {
        (void)o;
        return *this;
    }

    void add(int song) {
        if (count == cap) {  // full: move to an array of double size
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
