// Lab: Editor with undo. Fill in every TODO. main() is ready.
#include <iostream>
#include <string>
#include <vector>
using namespace std;

class History {
    vector<string> old;  // private: nobody can insert in the middle

public:
    // TODO: put text on top.
    void save(const string& text) { (void)text; }

    // TODO: true when nothing is saved.
    bool isEmpty() const { return true; }

    // TODO: remove the newest text and return it. "" when nothing is saved.
    string takeLast() { return ""; }

    int size() const { return (int)old.size(); }
};

class Editor {
    string text;
    History history;  // an Editor has a History

public:
    // TODO: save the old text, then add the word. Put a space between words.
    void type(const string& word) { (void)word; }

    // TODO: save the old text, then empty it. Do nothing when it is empty.
    void clear() {}

    // TODO: false when there is no history. Otherwise bring back the last text.
    bool undo() { return false; }

    void show() const { cout << "[" << text << "] undo steps: " << history.size() << "\n"; }
};

int main() {
    Editor e;
    int q;
    cin >> q;
    while (q--) {
        string cmd, word;
        cin >> cmd;
        if (cmd == "type") {
            cin >> word;
            e.type(word);
        } else if (cmd == "clear") {
            e.clear();
        } else if (cmd == "undo") {
            if (!e.undo()) cout << "nothing to undo\n";
        } else {
            e.show();
        }
    }
}
