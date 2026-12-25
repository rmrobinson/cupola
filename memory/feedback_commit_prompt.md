---
name: feedback-commit-prompt
description: Always ask the user before creating a git commit; never auto-commit after making changes
metadata:
  type: feedback
---

Always prompt the user for confirmation before running `git commit`. Do not auto-commit after completing a fix or change, even when the user asked for a fix to be made.

**Why:** User found auto-committing presumptuous — they want to control when commits happen.

**How to apply:** After making code changes, present what was done and ask "Should I commit this?" before touching git.
