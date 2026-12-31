<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/mark/gragas-plugin-sdk-banner-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/mark/gragas-plugin-sdk-banner-light.svg">
    <img src="docs/mark/gragas-plugin-sdk-banner-light.svg" width="470" alt="The gragas-plugin-sdk mark, a pair of braces around a teal dot, then gragas's feather in teal to indigo and the name.">
  </picture>
</p>

The Go SDK that [gragas](https://github.com/birdtable/gragas) plugins are written with.

A plugin is a WebAssembly module with a `plugin.json` manifest. It answers gragas's eight operations (`plan`, `entries`, `findings`, `rank`, `build`, `compare`, `report` and `comments`) for one tool, and gragas runs it with [wazero](https://wazero.io). This repository holds the SDK those plugins link, as one Go module, `github.com/birdtable/gragas-plugin-sdk`. The plugins that ship with gragas are in [gragas-plugins](https://github.com/birdtable/gragas-plugins).

## Use

```sh
go get github.com/birdtable/gragas-plugin-sdk
```

A plugin implements `plugin.Plugin`, embeds `plugin.Unsupported` for the operations it does not provide, and calls `plugin.Serve` from `main`:

```go
package main

import (
	"github.com/birdtable/gragas-plugin-sdk/plugin"
	"github.com/birdtable/gragas-plugin-sdk/sample"
)

func main() { plugin.Serve(sample.Tidy{}) }
```

That is `sample/cmd/tidy`, a complete plugin. Build it for WebAssembly with standard Go:

```sh
GOOS=wasip1 GOARCH=wasm go build -o plugin.wasm ./sample/cmd/tidy
```

`docs/packages.md` says what each package is for.

## Develop

`task pre-push` runs the checks (vet, vet as `linux/386`, a plugin's build for wasip1, `hatch oscode` for code that knows one operating system, the secret scan, `hatch leak`, the contract check). The tests are not among them: GitHub runs them on the pull request, and `task go-tests` runs them here. `hatch leak` needs `GRAGAS_NAMES_FILE`, the absolute path of a names list, and is red without it. Every tool the checks use is pinned, in `gate/pins.conf`, `tools/*.mod` or `tools.yaml`, so nothing is installed on the machine. `task hooks` runs them on commit and push, from a copy of `origin/main`'s hooks in the clone's git folder; run it again when `main` changes a hook. A push of a commit whose `hooks/` or hatch pin differ from `origin/main`'s is refused.

## Contributing and security

See [CONTRIBUTING.md](CONTRIBUTING.md). Report a vulnerability as [SECURITY.md](SECURITY.md) says.

## License

Apache-2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
