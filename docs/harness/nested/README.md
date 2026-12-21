# Nested CLAUDE.md texts (for the coordinator to place)

Claude Code loads `<folder>/CLAUDE.md` on demand when the builder works in that
folder. These texts are written by the Harness workstream; the folder owners (or
the coordinator) copy each one to `<folder>/CLAUDE.md`. Keep each under 40 lines:
they add to the builder's context every time it touches the folder.

| File here | Place at | Audience |
|---|---|---|
| backend.md | backend/CLAUDE.md | builder |
| ui.md | ui/CLAUDE.md | builder |
| cli.md | cli/CLAUDE.md | builder |
| content.md | content/CLAUDE.md | builder |

Never place one inside learner-kit/ (it has its own guard note).
