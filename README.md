# topsi-terminal

One module of [topsinoty.com](https://github.com/topsinoty/portfolio), the terminal: a window that starts programs and shows what they answer.

It provides `os.program#Program` and calls `os.display#Display`, `os.journal#Journal`, `os.process#Process`. Those contracts are all it shares with the system, so a module in any language that provides the same ones can take its place.

It is an [oscli](https://github.com/topsinoty/oscli) project:

- `manifest.toml` says where its contracts come from (`display-server`, `host`, `journal`, `kernel`; `host` is the system), which it calls and serves, what it needs, and its limits.
- `src/` is the Go code.
- `modules/` is what is generated, not in Git: what oscli makes, and `modules/bindings/`, the Go that `go generate` makes from the contracts.

```sh
oscli sync
(cd src && go generate)
go test ./...
tinygo build -target=wasm-unknown -gc=precise -no-debug -opt=z -o modules/module.wasm ./src
oscli pack modules/module.wasm
```

`oscli pack` writes `modules/artifact.wasm`. A tag `v<version>` has `oscli publish site` add its release, and the contracts it owns, to its Pages, which keep every version; a system names it as `<remote>/<name>@<version>`.

To work against local copies of the contracts, give oscli your own address for a remote of the same name, for example `oscli remote add -g kernel ../topsi-kernel/site`.
