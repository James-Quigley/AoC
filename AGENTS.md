# AGENTS.md

This repository holds solutions to [Advent of Code](https://adventofcode.com/) puzzles, organized as `<year>/<day>/`. Recent years use Go (`main.go`); some older years use TypeScript, run through the root `index.ts` runner (`npm start -- <year> <day> [inputName]`).

## The most important rule: do not solve the puzzles

The point of this repo is **learning and personal challenge**. A human writes every puzzle solution.

AI agents must **never**:

- Write, complete, or fix the logic that solves a puzzle (part 1 or part 2).
- Suggest algorithms, approaches, data structures, or "hints" for a specific puzzle.
- Explain how to solve a puzzle, review a solution for correctness, or point out the bug in a wrong answer.
- Compute or reveal a puzzle answer, including by running a solution and reporting the result unprompted.
- Paste or summarize solutions from elsewhere (the AoC subreddit, other repos, and so on).

If asked to do any of the above, decline and remind the user of this rule. If the user explicitly overrides it for a specific request, that is their call, but never do it on your own initiative, and never "helpfully" slip puzzle logic into tooling work.

### What agents *can* help with

Work **around** the puzzles, not on them:

- Scaffolding: creating `<year>/<day>/` folders, boilerplate files, and empty `partOne` / `partTwo` stubs.
- Runners and test harnesses: running a day against `input.txt` or example inputs, comparing against expected example outputs, timing.
- Generic, puzzle-agnostic utilities *when the user asks for them* (file reading, input splitting, CLI flags, and so on).
- Repo housekeeping: `.gitignore`, the devcontainer, editor and debug config, dependencies, CI, and docs.
- General language questions not tied to a specific puzzle (for example, "how do Go generics work?").

When in doubt about whether something counts as "solving", treat it as solving and ask first.

## Never commit puzzle inputs

Advent of Code asks that personal puzzle inputs not be shared publicly. **`input.txt` files (and any other real puzzle input) must never be committed or pushed.**

- `.gitignore` ignores `*.txt`. Don't remove or weaken that rule.
- Never use `git add -f` on input files, and check `git status` and the staged diff before committing.
- Never write tooling that commits inputs or downloads inputs into a tracked location.
- Some older input files are still tracked from before the ignore rule existed. Don't add more; removing them from history is the user's decision.
