# globalwrites

A Go analyzer that reports every write to a package-level variable. The rule it holds: a package-level `var` is fixed
where it is declared and never written after; state that changes lives in a value created and passed down.

```go
package shop

import "sync"

var (
	prices = map[string]int{"tea": 3}
	mu     sync.Mutex
)

func Raise(item string) {
	mu.Lock()
	defer mu.Unlock()
	prices[item]++
}
```

```
prices.go:11:2: write to package-level variable mu (declared at prices.go:7): call of pointer-receiver method Lock, which takes its address
prices.go:12:8: write to package-level variable mu (declared at prices.go:7): call of pointer-receiver method Unlock, which takes its address
prices.go:13:2: write to package-level variable prices (declared at prices.go:6): increment of an element through the map it holds
```

## What it reports

One diagnostic per write, at the write, in the package that writes, whichever package declares the variable. Test
files, `init` and other variables' initializers are checked like any other code.

- assignment: `x = v`, `x += v`, `x++`, `x--`, `for x = range`, `x = append(x, v)`, `pkg.X = v`;
- a write to an element or field of the variable's own storage: `x[i] = v` on an array, `x.f = v`;
- a write through the map, slice or pointer it holds: `x[k] = v`, `*x = v`, `x.f = v` with `x` a pointer;
- its address taken, since whoever holds the address may write: `&x`, `&x.f`, `&x[i]`, `x[:]` on an array or a pointer
  to one, and a method with a pointer receiver called on it, or on a field or element of it, or taken as a method value
  (`mu.Lock()`, `n.Add(1)`, `once.Do(f)`, `x.mu.Lock()`, `f := x.Set`), which Go turns into `(&x).Lock()`;
- the builtins `delete`, `clear` and `copy` with the variable as their first argument.

Not reported, as they are no write of the variable: reads; a send, receive or `close` on a channel it holds; a
value-receiver method; a `sync.OnceValue` function called; the blank identifier; constants.

Cases the language decides:

- A write in `init` is reported: declare the variable with its value, or with a call that computes it.
- `flag.BoolVar(&x, …)` and every other registration by address is `&x`, reported: register with `flag.Bool` and keep
  the pointer it returns, or put the allow comment on `x`.
- A `//go:embed` variable is written by the compiler, never by code: nothing is special about it.
- A file with the standard `// Code generated … DO NOT EDIT.` header ([go.dev/s/generatedcode](https://go.dev/s/generatedcode))
  is not reported on, since only its generator can change it (a test binary's generated main, for one, sets variables
  of package testing); golangci-lint leaves out such files' issues by default, and go vet now does the same. An allow
  comment in one still holds. A write from a hand-written file to a variable a generated file declares is reported, and
  a hand-written file that imports "C" is checked, though cgo rewrites it under a generated header.

## The allow comment

The one exception is named on the variable's declaration, with its reason:

```go
//globalwrites:allow set once by main from its flags
var logLevel = slog.LevelInfo

var (
	//globalwrites:allow a cache its callers cannot observe
	cache = map[string][]byte{}

	verbose bool //globalwrites:allow registered with flag.BoolVar by main
)
```

It lets through every write of that variable, from any package.

A variable declared in another module (the standard library's, a dependency's) cannot carry that comment, so its
write is allowed at the write instead: on the line of the write or of its statement, or alone on the line above.
Its diagnostic says so. On a package-level `var` whose initializer writes another module's variable
(`var args = &os.Args`), the comment allows that write, not the declared variable.

```go
//globalwrites:allow the documented way to hold off a fork while a descriptor is set up
syscall.ForkLock.RLock()
defer syscall.ForkLock.RUnlock() //globalwrites:allow as above
```

"Another module" is the module the driver (go vet, golangci-lint, the standalone command) gives the variable's
package, when that differs from the analysed package's, so a module nested under this one's path is another; a
package given no module (the standard library) is another unless its path is under this module's. With no module
information for the analysed package (a GOPATH build), every package but the analysed one and its external test
package counts as another.

A comment with no reason is reported and allows nothing, as is one that stands on no single `var` declaration and at
no write of another module's variable (a parenthesised group's doc comment, a `const`, a local variable), and one at
a write of this module's variable, whose comment belongs on its declaration: one place per variable. There is no other
configuration: no settings, patterns or built-in exemptions by name or type.

## Run it

On its own, or as go vet's tool:

```sh
go install github.com/newlix/globalwrites/cmd/globalwrites@latest
globalwrites ./...
go vet -vettool="$(command -v globalwrites)" ./...
```

Or as a tool of the module, kept at the version go.mod names:

```sh
go get -tool github.com/newlix/globalwrites/cmd/globalwrites
go vet -vettool="$(go tool -n globalwrites)" ./...
```

### As a golangci-lint v2 module plugin

The plugin's package is `github.com/newlix/globalwrites/golangci`. Build a golangci-lint that holds it with a
`.custom-gcl.yml` beside your `.golangci.yml`:

```yaml
version: v2.15.0
plugins:
  - module: github.com/newlix/globalwrites
    import: github.com/newlix/globalwrites/golangci
    version: v0.1.0 # a tag of this module
```

```sh
golangci-lint custom   # writes ./custom-gcl
./custom-gcl run ./...
```

and enable it in `.golangci.yml` (it takes no settings):

```yaml
version: "2"
linters:
  enable: [globalwrites]
  settings:
    custom:
      globalwrites:
        type: module
        description: reports every write to a package-level variable
```

## What it cannot see

- A write through a copy of what the variable holds: `m := table; m[k] = v`, or a map, slice or pointer passed to a
  function that writes it.
- A method called on a pointer or interface the variable holds, the pointer passed as it is (`mu.Lock()` with `mu` a
  `*sync.Mutex`, `buf.Write(p)` with `buf` a `*bytes.Buffer`, or a method promoted through an embedded pointer).
- `append` into the backing array of a slice the variable holds: `append(items[:0], v)`.
- Writes by `reflect`, `unsafe` or `//go:linkname`, and in files a build tag leaves out of the run.

## Development

The gate is `./gate.sh`: `golangci-lint fmt --diff` prints nothing, `golangci-lint run ./...` gives no issue,
`govulncheck ./...` finds no known vulnerability the code reaches (it needs the network; all three from `tools.mod`),
`go test -count=1 ./...` passes, and the analyzer reports nothing on this module's own source.

MIT License.
