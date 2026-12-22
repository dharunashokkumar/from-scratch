#include <iostream>
#include <string>
#include <vector>
using namespace std;

class History {
    vector<string> old;

public:
    void save(const string& text) { old.push_back(text); }
    bool isEmpty() const { return old.empty(); }
    string takeLast() {
        if (old.empty()) return "";
        string s = old.back();
        old.pop_back();
        return s;
    }
    int size() const { return (int)old.size(); }
};

class Editor {
    string text;
    History history;

public:
    void type(const string& word) {
        history.save(text);
        if (!text.empty()) text += " ";
        text += word;
    }
    void clear() {
        if (text.empty()) return;
        history.save(text);
        text = "";
    }
    bool undo() {
        if (history.isEmpty()) return false;
        text = history.takeLast();
        return true;
    }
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
