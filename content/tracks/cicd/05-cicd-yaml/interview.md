### Q: What is YAML, and how is it different from JSON?
**Mode:** no-ai

YAML is a text format for configuration. It describes maps, lists and simple
values, just like JSON. JSON uses brackets and quotes everywhere, so it is strict
and good for programs that talk to each other. YAML uses indentation and allows
comments, so people read and write it more easily. The price is that a wrong space
or an unquoted value can change the meaning without an error.

**Follow-ups:**
- Can a YAML parser read JSON? (Almost always. YAML 1.2 was designed so that JSON files are valid YAML.)

### Q: What is wrong with `python-version: 3.10`?
**Mode:** no-ai

Without quotes the parser reads a number, and as a number 3.10 is 3.1. So the tool
looks for Python 3.1, which is not what I want. I write `"3.10"` in quotes. My rule:
everything that looks like a number or a date but is a name gets quotes, so
versions, phone numbers, and codes with a zero at the front.

**Follow-ups:**
- Which other values are dangerous? (`no`, `yes`, `on` and `off`. Older parsers read them as true or false.)

### Q: When do you use `|` and when `>`?
**Mode:** no-ai

Both start a text over several lines. `|` keeps the line breaks, so I use it for
scripts, where each command needs its own line. `>` folds the lines into one, so I
use it for long descriptions. Both keep a line break at the end. If that matters, I
add a minus: `|-` or `>-`.

**Follow-ups:**
- What happens to a script with `>`? (The commands are joined into one line, so the second command becomes part of the arguments of the first.)

### Q: How do you find a mistake in a long YAML file?
**Mode:** no-ai

First I ask whether it is YAML at all: I load it with a parser and read the line and
column of the first error. The real mistake may be one line higher. If it loads, I
print what the parser understood, for example as JSON, and compare it with what I
meant. Then I check it against the tool: actionlint for GitHub workflows, or the
lint function of GitLab. So I do not need a push for each try.

**Follow-ups:**
- How do you prevent such mistakes in a team? (A YAML plugin in the editor, and a lint step in the pipeline.)
