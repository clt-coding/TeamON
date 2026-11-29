# Contributing to TeamON

How we work in this repository. For how the project is structured (and where the Go backend goes), see [ARCHITECTURE.md](ARCHITECTURE.md).

## Workflow at a glance

1. Create a story (GitHub issue), unless the change is small.
2. Assign yourself and move the story to **In Progress**.
3. Create a branch from `main`.
4. Implement, test, commit, push.
5. Open a pull request, assign yourself, write the description.
6. When CI passes, **squash merge** into `main`.

---

## 1. Create a story

Every task starts as a story (a GitHub issue in [clt-coding/TeamON](https://github.com/clt-coding/TeamON/issues)).

**Small things don't need a story.** Typo fixes, a one-line style tweak, bumping a dependency and similar quick changes can go straight to a branch and PR.

Story template:

```markdown
## Description

## Scope

* ...
* ...

## Acceptance criteria

* [ ] ...
* [ ] ...
```

- **Description**: what the problem or feature is and why it's needed.
- **Scope**: what's included (and, if it helps, what isn't).
- **Acceptance criteria**: checkable conditions that say when the story is done.

## 2. Start the story

When you start working on a story:

- assign yourself as the **assignee**
- move the story to **In Progress** on the project board

## 3. Create a branch

Always branch off the latest `main`:

```bash
git checkout main
git pull
git checkout -b feat/short-description
```

Branch names use a type prefix plus a short kebab-case description:

| Prefix   | Use for                                      | Example                               |
| -------- | -------------------------------------------- | ------------------------------------- |
| `feat/`  | new features or visible changes              | `feat/redesign-player-card`           |
| `fix/`   | bug fixes                                    | `fix/rank-slider-overflow`            |
| `chore/` | tooling, dependencies, config, cleanup       | `chore/upgrade-vite`                  |
| `ci/`    | GitHub Actions and CI pipeline changes       | `ci/frontend-tests`                   |

Rules: lowercase only, words separated by `-`, short but descriptive.

## 4. Naming files

The frontend lives in `frontend/src`. Follow the existing structure:

- **Components and pages**: one folder per component, named in `PascalCase`. The folder contains:
  ```
  PlayerCard/
  ├── PlayerCard.tsx          # component
  ├── PlayerCard.module.css   # styles (CSS modules)
  ├── PlayerCard.test.tsx     # tests
  └── index.ts                # re-export
  ```
- **Where components go**:
  - `components/ui/`: generic reusable UI (Button, Icon, Logo…)
  - `components/layout/`: app layout (Sidebar, Topbar…)
  - `components/<domain>/`: domain components (e.g. `components/player/`)
  - `pages/<PageName>/components/`: components used by only one page
- **Hooks**: `camelCase` starting with `use`, e.g. `useFilteredPlayers.ts`
- **Utilities**: `camelCase`, e.g. `utils/cx.ts`
- **Types**: `camelCase` files in `types/`, e.g. `types/player.ts`
- **Tests**: next to the file they test, same name plus `.test.ts` or `.test.tsx`
- **Styles**: `*.module.css` for component styles, global styles in `styles/`
- **Static assets**: lowercase kebab-case in `frontend/public/`, e.g. `green-mushroom-icon.svg`

The backend (Go) follows Go conventions instead: `snake_case.go` files and `*_test.go` tests. See [ARCHITECTURE.md](ARCHITECTURE.md#go-conventions).

## 5. Commit and push

Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/) and match the branch type:

```
feat: add rank range filter
fix: correct role icon size on mobile
chore: upgrade eslint
ci: run tests on pull requests
```

- Write the message in imperative mood, lowercase, no period at the end.
- Use just the **title line**, with no body.

Before pushing, run checks locally from `frontend/`:

```bash
npm run lint
npm run test:run
npm run build
```

For the backend, from `backend/`:

```bash
go vet ./...
go test ./...
go build ./...
```

## 6. Open a pull request

Push your branch and open a PR against `main` on GitHub:

- assign yourself as the **assignee**
- link the story in the description
- fill in the PR template below

PR description template:

```markdown
Story title [#01](https://github.com/clt-coding/TeamON/issues/01)

## Summary
Short description of what was done.

## Changes

* ...
* ...

## Testing

* what was done for testing, and whether the tests pass
* ...

## Screenshots
Add if it's a visual change.
```

The PR title should follow the commit message format (e.g. `feat: redesign player card`), because it becomes the squash commit title.

## 7. Merge

When all CI checks pass (lint, tests, build), **squash merge** the PR.

- This keeps one clear commit per story on `main`, the main commit of the story.
- Smaller intermediate commits are summarized in the squash commit description / PR **Changes** list instead of showing up in history.
- Delete the branch after merging.
- Close the story if GitHub didn't close it automatically.

Never merge a PR with failing CI.
