# topsi-terminal

One module of [topsinoty.com](https://github.com/topsinoty/portfolio), the terminal: a window that starts programs and shows what they answer.

It provides `os.program#Program` and calls `os.display#Display`, `os.journal#Journal`, `os.process#Process`. Those contracts are all it shares with the system, so a module in any language that provides the same ones can take its place.

It is an [oscli](https://github.com/topsinoty/oscli) project:

- `manifest.toml` says which contracts it calls and serves, what it needs, and its limits.
- `contracts/` holds no contract of its own. oscli fetches the ones it uses.
- `bindings/` is Go generated from the contracts by `go generate`, kept in Git so a clone builds with Go alone.

Once, to say where the contracts come from:

```sh
oscli system https://topsinoty.com/assets/system
oscli remote add host https://topsinoty.com/assets/system
oscli remote add display-server https://topsinoty.github.io/topsi-display-server
oscli remote add journal https://topsinoty.github.io/topsi-journal
oscli remote add kernel https://topsinoty.github.io/topsi-kernel
```

Then:

```sh
oscli sync
go generate
go test ./...
tinygo build -target=wasm-unknown -gc=precise -no-debug -opt=z -o module.wasm .
oscli pack module.wasm
```

`oscli pack` writes `artifact.wasm`. A tag `v<version>` publishes it as a release.
