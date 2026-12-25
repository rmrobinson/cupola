# Memory Index

- [Never kill-by-port with xargs](feedback_kill_by_port.md) — use tracked PIDs instead of `lsof -ti:<port> | xargs kill`; can kill Firefox
- [Fetch content before writing a parser](feedback_fetch_before_parsing.md) — always `curl` the real URL first; for device sensor arrays use a debug log dump; skipping this caused three costly rewrites (Ecowitt structure, canada.ca table, Ecowitt rain IDs)
- [Implementation phase status](project_phase_status.md) — Phases 1–14, 16–22, 25, 26 complete; remaining: 15 (house/WebRTC), 23 (IMAP dispatcher), 24 (IMAP handlers)
- [Anchor binary name in .gitignore](feedback_gitignore_anchor.md) — use `/cupola` not `cupola`; bare name matches path components too
- [Internet connectivity monitor](project_connectivity_monitor.md) — planned but not built; pauses internet collectors + yellow banner on outage; key decisions: generate_204 default URL, clear vehicles state, keep alerts state, IMAP depends on check
- [Always prompt before committing](feedback_commit_prompt.md) — never auto-commit; ask the user before running git commit
