---
name: infer-references
description: Infer how this project is actually written and save it as path-scoped rules in .claude/rules. Use when the user asks to infer, detect, record, refresh or standardize the project's rules, conventions, patterns or references ("salvar as rules do projeto", "atualizar as convenções", "qual é o padrão aqui?"). Do not use for a one-off code review or for formatting that gofmt already handles.
license: MIT
---

# Infer references

Read the code, find the decisions it follows, and save each one as a short rule
that future sessions load. Document what the project does, not what it should do.

Adapted from Laravel Boost's `infer-conventions` (MIT) for this Go + plain JavaScript project.

## What earns a rule

- **Evidence:** at least 3 consistent examples and no meaningful rival, or one deliberate, commented security boundary.
- **A decision:** without the rule, the next agent would plausibly do something else. Skip language and framework defaults and anything `gofmt` or `go vet` enforces.
- **Deliberate absences count:** "no framework, no bundler, no npm dependencies" is a rule.
- **Conflicts are not rules.** If two styles coexist, report the split and ask. Never record a preferred winner while the code is mixed.

## Steps

1. **Orient.** Read `.claude/rules/*.md` first, so that nothing is recorded twice. Then `README.md`, `go.mod`, `Dockerfile`, `compose.yaml`.
2. **Sweep** each area and give each dimension a verdict (pattern, conflict, default, no signal):
   - Frontend (`webui/html/**`): tokens, shared component classes, breakpoints, DOM construction, modules, routes, user-facing text, accessibility.
   - HTTP API (`webui/*.go`): routing, input validation, error responses, caching, sanitizing.
   - Downloads and storage (`libjw/**`, `helpers/**`): origins, size limits, atomic writes, paths.
   - Tests and build: test style, build tags, container restrictions.
3. **Check existing rules against the code.** Fix or remove a rule that the code no longer follows.
4. **Confirm.** Show the candidates in one batch with file evidence. Skip this step only if the user already asked to save them directly.
5. **Record** in the area file below, then list what was added, changed, removed or left as a conflict.

## Format

One file per area in `.claude/rules/`, with the paths it applies to:

```markdown
---
paths:
  - "webui/html/**"
---
# Frontend UI

- Use the `--space-*` tokens for padding, margin and gap.
```

Each rule is one or two imperative lines. Name the symbol or token to use. Leave out
counts, dates, history and file lists: those are evidence for step 4, not part of the rule.
