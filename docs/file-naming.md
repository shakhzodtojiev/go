# File naming rules and best practices

This document explains how to name files and folders in this repo: Markdown documents, special files and Go code.

## Summary

| What | Style | Example |
|---|---|---|
| Markdown documents (`docs/`) | kebab-case (hyphens) | `go-uzbek-resources.md` |
| Folders | kebab-case, lowercase | `docs/`, `getting-started/` |
| Special files (repo root) | UPPERCASE | `README.md`, `LICENSE` |
| Go source files | snake_case (underscores) | `file_reader.go` |
| Go test files | source file name + `_test` | `file_reader_test.go` |
| Go packages and their folders | one lowercase word | `filereader/` |
| Images and other files | kebab-case | `goroutine-diagram.png` |

## 1. Markdown files: why hyphens (-)?

**Rule:** document files are lowercase, with words separated by hyphens.

```
docs/go-uzbek-resources.md       ✅
docs/file-naming.md              ✅
docs/go_uzbek_resources.md       ❌ underscores
docs/GoUzbekResources.md         ❌ CamelCase
docs/go uzbek resources.md       ❌ spaces
```

Reasons:

1. **Easy to read in a URL.** On GitHub the file opens at `.../docs/go-uzbek-resources.md`. Hyphens separate the words clearly.
2. **They don't disappear in links.** When a link is underlined, an underscore (`_`) hides inside the underline, while a hyphen stays visible.
3. **Search engines understand them.** According to Google's developer documentation style guide, search engines read hyphens as spaces between words, but usually don't recognize underscores.
4. **No clash with Markdown.** In Markdown, `_text_` means italics. When a file name is written in running text, underscores can sometimes break the formatting.
5. **It's what most projects do.** For example, Google's docs and the Go blog (`package-names.md`) use kebab-case file names.

## 2. General rules

- **Lowercase only.** macOS and Windows treat `Readme.md` and `readme.md` as the same file by default, while Linux treats them as two different files. Lowercase avoids these mistakes.
- **Only ASCII letters, digits, `-` and `.`.** Avoid spaces, accented letters and the apostrophes used in Uzbek (`o'`, `g'`): they turn into `%20`, `%27` and similar codes in URLs.
  - `o'rganish-rejasi.md` ❌ → `learning-plan.md` ✅
- **Short and meaningful.** The name should say what the file is about: `goroutine-notes.md`, not `notes.md`.
- **Always use the `.md` extension.** `.markdown` also works, but `.md` is the common choice.
- **Prefix with numbers when order matters.** Use two digits so the order stays correct:

```
docs/
├── 01-installation.md
├── 02-first-program.md
├── 03-variables.md
└── 10-goroutines.md
```

- **Use ISO dates for dated entries:** `2026-12-25-first-goroutine.md` (year-month-day). Names like this sort themselves in the right order.
- **One style per repo.** Whatever style you choose, use it everywhere.

## 3. Special files: UPPERCASE

Standard files in the repo root are written in capital letters. GitHub recognizes them automatically and shows them separately.

| File | Purpose |
|---|---|
| `README.md` | Main information about the project, the first page people see |
| `LICENSE` | The license (with no extension, or `LICENSE.md`) |
| `CHANGELOG.md` | List of changes in each version |
| `CONTRIBUTING.md` | How to contribute to the project |
| `CODE_OF_CONDUCT.md` | Community rules of behavior |
| `SECURITY.md` | How to report a security problem |

Underscores in these files (`CODE_OF_CONDUCT.md`) are normal, because these are the established names.

## 4. Go files: snake_case

Go has a different rule. Source files are lowercase, with **underscores** between words, and a test file has the same name as the file it tests, plus `_test`.

```
go/
├── main.go
├── main_test.go         ✅  tests for main.go
├── file_reader.go       ✅
├── file-reader.go       ❌  compiles, but hyphens are very rare in Go
├── fileReader.go        ❌  CamelCase
└── test.go              ❌  not a test file: the name must end in _test.go
```

Go has no official rule for separating words in a file name. Google's Go style guide allows underscores, and the standard library has both `file_posix.go` and `filetransport.go`. This repo always uses underscores.

Every `.go` file must start with a `package` line (only comments can come before it). An empty file breaks the build: `expected 'package', found 'EOF'`.

Some names have a special meaning for the `go` command:

| Name | What happens |
|---|---|
| `*_test.go` | Compiled only by `go test` |
| `*_linux.go`, `*_windows.go`, `*_arm64.go` | Compiled only for that operating system or processor |
| Names starting with `_` or `.` | Ignored |
| `testdata/` | Ignored; a place for files the tests need |
| `internal/` | Its packages can be imported only by code in the folder that contains it |

Be careful with the second row: a file called `notes_windows.go` is left out of the build on Linux and macOS, without any message.

Go's other naming conventions (Effective Go, Go Code Review Comments):

| What | Style | Example |
|---|---|---|
| Packages | one lowercase word | `strings`, `filereader` |
| Variables, functions, types, constants | mixedCaps | `userName`, `readFile`, `maxSize` |
| The same, when other packages can use them | MixedCaps | `ReadFile`, `FileReader`, `MaxSize` |
| Interfaces with one method | method name + `-er` | `Reader`, `Writer` |
| Abbreviations | all one case | `userID`, `parseURL` |
| Module path (`go.mod`) | the repo's address | `github.com/shakhzodtojiev/go` |

An uppercase first letter is more than style: it is what makes a name visible to other packages. Constants follow the same rule, so write `MaxSize`, not `MAX_SIZE`.

`go build` names the program after the last part of the module path. In this repo that gives a file called `go`, which `.gitignore` leaves out. Don't run `go install` here: it would install a program called `go`, which could get in the way of the real `go` command.

`go fmt` fixes code formatting, and `go vet` catches likely bugs. Neither checks names; `staticcheck` can, if you turn on its ST1003 check.

## 5. Markdown writing best practices

- **One `#` heading.** Each file has one main heading; the rest are `##`, `###`.
- **Heading order.** Don't jump from `##` straight to `####`.
- **Language names on code blocks.** Write ` ```go `, ` ```bash ` so the code is syntax-highlighted.
- **Relative links.** Link to files inside the repo like `[Resources](go-uzbek-resources.md)`, not with a full URL. That way the link also works on other branches and forks.
- **Blank lines.** Leave one blank line before and after headings, lists and code blocks.
- **Long lines.** Starting each sentence on a new line makes `git diff` easier to read.
- **Images in their own folder.** `docs/images/` or `docs/assets/`, with kebab-case names.
- **A linter.** Tools such as `markdownlint` find mistakes in Markdown.

## 6. Layout of this repo

```
go/
├── README.md                   # about the project
├── go.mod                      # module path and Go version
├── go.sum                      # checksums of dependencies (none yet)
├── .gitignore
├── main.go                     # Go code (snake_case)
├── main_test.go                # tests for main.go
├── examples/                   # small programs, each with a main.go and a main_test.go
│   ├── domaintoip/
│   ├── ipnetworks/
│   ├── iptodomain/
│   ├── stringmethods/
│   └── tcpecho/
└── docs/
    ├── about-go.md             # what Go is
    ├── file-naming.md          # this document (kebab-case)
    └── go-uzbek-resources.md   # Go learning resources in Uzbek
```

Each example has its own folder, because a folder can hold only one Go package, and a package only one `main` function.

## Sources

- Google developer documentation style guide, file names: https://developers.google.com/style/filenames
- Effective Go, names: https://go.dev/doc/effective_go#names
- Go Code Review Comments: https://go.dev/wiki/CodeReviewComments
- Google Go style guide, underscores: https://google.github.io/styleguide/go/decisions#underscores
- Special file names: `go help test`, `go help packages`, `go help buildconstraint`
