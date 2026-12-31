# The SDK packages

The Go SDK a plugin for gragas is written on. One module, `github.com/birdtable/gragas-plugin-sdk`. Every public
package but `declarative` and `declarative/harness` is standard library only, so it builds for `wasip1` with standard
Go and runs natively under `go test`.

A plugin implements `plugin.Plugin`, embeds `plugin.Unsupported` for the operations it does not provide, and calls
`plugin.Serve` from `main`. The SDK reads one request from stdin, calls the operation and writes one answer to
stdout; it sorts every answer by the order rules of the plugin contract, answers `unsupported` for what it
does not know, ends a request it cannot read in a `bug` error, and names the author's own faults (a key given twice,
a mark missing) as a `bug` that says where.

| Package | Holds |
|---|---|
| `plugin` | `Serve`, `ServeIO`, the interface `Plugin`, `Unsupported`, and the errors `Unsupportedf`, `Unreadablef`, `Refusedf`, `Bugf`, and `RefuseUnsafePath` and `RefuseUnsafePaths`, which refuse a config path that would land outside the scratch folder; and `LastRun` and `Given`, the last result of a run in `have` and whether a value is something |
| `declarative` | the declarative adapter's reader and writer, the tool version range (`ParseRange`, `InRange`), and `Guard`, which answers unsupported for a tool version outside a plugin's range in each of the operations that name a tool version |
| `declarative/harness` | `ReadHarness`, which reads the manifest of an agent harness's plugin, and `Harness`, `FilePattern` and `Hook`, what it holds |
| `wire` | the types of the wire schema |
| `contract` | the contract number, the three schemas as copied, and `PIN`, the one line naming the gragas commit they were copied at |
| `sarif` | SARIF output to findings |
| `scratch` | cutting the scratch folder from a printed path |
| `plugintest` | for a plugin's own tests: `Cases` holds the saved cases a plugin makes from Go values, `Replay` those whose requests are on disk, and `Answer` serves one request. No package that a plugin's `main` links may import it |
| `sample` | a sample plugin on `Serve`, `sample/cmd/tidy` its main |

The module names no tool: the plugins' folders do.

## The wire types

`wire` is hand-written to the schema's shapes until gragas's generator writes it; its output replaces
`wire/wire.go`, and the package keeps its names. `TestEveryEnumHereIsTheSchemasOwn` holds each list of names to the
pinned schema.

## Checks run here

```sh
go vet ./...
go test -count=1 ./...
GOOS=wasip1 GOARCH=wasm go build ./...
GOOS=wasip1 GOARCH=wasm go build -o plugin.wasm ./sample/cmd/tidy
go test -run '^$' -fuzz '^FuzzParse$' -fuzztime 15s ./sarif   # likewise FuzzText in ./scratch
```

Each parser of a tool's output (`sarif.Parse`, `scratch.Text`) has a fuzz target with seeds. An error's `path` is a
JSON pointer: `jsontext.Pointer` of the standard library writes one. Running the sample as a `.wasm` under gragas's `plugin test` waits on the engine's wasm host.
