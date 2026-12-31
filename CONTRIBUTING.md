# Contributing

Thanks for helping. Open an issue first for anything larger than a small fix, so the change fits the SDK's contract with gragas before you write it.

- Pull requests go to `main`. Keep one change to a pull request.
- Run `task pre-push` before you push. It runs vet, the 32-bit vet, a plugin's build for wasip1, `hatch oscode` for code that knows one operating system (its lists under `gate/` only fall), the secret scan, `hatch leak` and the contract check. It runs no test: GitHub runs them on the pull request, and `task go-tests` runs them here. `hatch leak` needs `GRAGAS_NAMES_FILE`, the absolute path of a names list, and is red without it. `task hooks` arms it as a git hook once per clone, from a copy of `origin/main`'s hooks. Go and every tool the checks use are pinned, in `gate/pins.conf`, `tools/*.mod` or `tools.yaml`; nothing is installed on the machine.
- A change to the contract (`contract/`, `wire/`) is made in [gragas](https://github.com/birdtable/gragas) first; this module holds a copy, and `contract/PIN` names the gragas commit it was copied at.
- Every package but `declarative` uses only the standard library; keep it so.
- Add a test with the change, and a fuzz seed where it reads a tool's output.

Report a security problem as [SECURITY.md](SECURITY.md) says, never in a public issue.
