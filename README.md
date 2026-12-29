# topsi-terminal

One module of [topsinoty.com](https://github.com/topsinoty/portfolio), the terminal: a window that starts programs and shows what they answer.

It provides `os.application#Application` and calls `os.display#Display`, `os.displaymanager#DisplayManager`, `os.loader#Loader`. Those contracts are all it shares with the system, so a module in any language that provides the same ones can take its place.

- `contracts/` holds the Smithy file of every contract it uses. All are copies of the released versions, which never change.
- `manifest.toml` says which of them it provides and calls, and what it needs.
- `bindings/` is Go generated from `contracts/` by `scripts/contracts/bind.py` in the system's repository.

Go and [TinyGo](https://tinygo.org) are all it takes:

```sh
go test ./...
tinygo build -target=wasm-unknown -gc=conservative -no-debug -opt=z -o module.wasm .
```

A tag `v<version>` publishes the result as a release, and the system's build makes a component of it.
