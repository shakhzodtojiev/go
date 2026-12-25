# Go in Uzbek: learning resources

Resources for learning the Go programming language in Uzbek, as of December 2026.

## Where to start

The easiest starting point is **Gopher.uz**, the documentation site of the Uzbek Go community. It goes from installation to concurrency, testing and databases, in Uzbek Latin script, and each topic ends with exercises. Some technical terms (struct, slice, goroutine, channel) are kept in English.

- Site: https://gopher.uz
- Blog: https://blog.gopher.uz

Two well-known introductions to Go also have Uzbek translations:

- **Go by Example**: all 85 example programs, with the explanations in Uzbek. https://elchintoyirov.github.io/gobyexample/
- **A Tour of Go**: the official interactive tour. The translation was last updated in December 2020, so it has nothing on generics. https://github.com/faxriddin/go-tour-uz

## Courses

- **UzbekDevs, Go Lang** (text, for beginners): 33 lessons, from syntax to goroutines, channels and the basics of backend work. https://uzbekdevs.uz/darsliklar/go-lang
- **go-lang.uz** (text): numbered lessons from the first program to goroutines and web APIs, plus data structures and algorithms. https://go-lang.uz
- **Mohirdev, GO dasturlash tili** (video, free): about an hour of short lessons by Farhod Dadajonov, for people who already know another language. https://mohirdev.uz/kurslar/go-dasturlash-tili/
- **Go lessons on YouTube** by the same author: https://www.youtube.com/playlist?list=PL_WK6W0Gn1I4LW8Iur4V6GF16hnZi3-6_
- **Mohirdev, Golang Praktikum** (paid): a longer backend course with Go, SQL, authentication and testing. https://go.mohirdev.uz

## Community

- **Gofer O'zbekiston** is the Uzbek community focused on Go, and runs Gopher.uz. On Telegram: https://t.me/goferuz
- The community is part of **Floss O'zbekiston**: https://floss.uz/work
- **Go Developers Uz** is a separate Telegram group: https://t.me/golangdevs_community

## Projects on GitHub

- `gofer-uz/website`: source of Gopher.uz. https://github.com/gofer-uz/website
- `gofer-uz/examples`: complete Go projects to run and read, starting with a login backend. https://github.com/gofer-uz/examples
- `gofer-uz/bot`: a Telegram bot written in Go for the community. https://github.com/gofer-uz/bot
- `elchintoyirov/gobyexample`: source of the Go by Example translation. https://github.com/elchintoyirov/gobyexample
- `dFarkhod/golang-darslari`: the code from the YouTube lessons. https://github.com/dFarkhod/golang-darslari

## Articles (in Uzbek)

- **Go — UzbekDevs Wiki** (for beginners): the language's history, goroutines and channels, and where Go is used. https://uzbekdevs.uz/wiki/go
- **Golangda autentifikatsiya platformasi** ("An authentication platform in Go", more advanced): a login backend with bcrypt, PostgreSQL, sessions and JWT. https://blog.gopher.uz/posts/auth-platform/

## Not found

- No Go book in Uzbek turned up.
- It could not be confirmed that the online copy of the translated tour (http://go-tour-uz.appspot.com) still works, only its source code.

## Suggested learning plan

The names in italics are sections of Gopher.uz.

1. *Asoslar*: installation, variables, loops, functions, slices and maps.
2. *Tuzilmalar va Interfeyslar* and *Xatoliklar*: structs, methods, interfaces and error handling.
3. *Concurrency* is what Go is best known for: goroutines, channels and `select`. Take your time with it.
4. *Testlash*, *Modullar va Paketlar* and *Standart Kutubxona*: tests, packages and the standard library.
5. After each topic, write a small example in `examples/` and check it with `go test ./...`.
