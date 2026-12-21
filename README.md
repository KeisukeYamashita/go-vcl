# VCL

```
      ::::::::   ::::::::    :::     :::  ::::::::  :::  
    :+:    :+: :+:    :+:   :+:     :+: :+:    :+: :+:   
   +:+        +:+    +:+   +:+     +:+ +:+        +:+    
  :#:        +#+    +:+   +#+     +:+ +#+        +#+     
 +#+   +#+# +#+    +#+    +#+   +#+  +#+        +#+      
#+#    #+# #+#    #+#     #+#+#+#   #+#    #+# #+#       
########   ########        ###      ########  ########## 
```

> VCL parser written in Go

[![Test][test-badge]][test]
[![Lint][lint-badge]][lint]
[![Go Reference][go-reference-badge]][go-reference]
[![Go Report Card][go-report-card-badge]][go-report-card]
[![License][license-badge]][license]
[![DeepSource][deepsource-badge]][deepsource]

## Install

Requires Go 1.27 or later.

```console
$ go get github.com/KeisukeYamashita/go-vcl/vcl
```

## Usage

### Decode into a struct

Use `github.com/KeisukeYamashita/go-vcl/vcl` to read declarations from a VCL file.
For example, [example/vcl.vcl](./example/vcl.vcl) contains this ACL alongside a backend and a subroutine.

```vcl
acl purge_ip {
    "127.0.0.1";
    "192.0.2.0"/24;
}
```

Tag the fields you want to read. Other declarations are parsed and left out of the result.

```go
type Root struct {
    ACLs []ACL `vcl:"acl,block"`
}

type ACL struct {
    Name    string   `vcl:",label"`
    Entries []string `vcl:",flat"`
}

data, err := os.ReadFile("example/vcl.vcl")
if err != nil {
    log.Fatal(err)
}
var r Root
if errs := vcl.Decode(data, &r); len(errs) > 0 {
    log.Fatal(errs)
}
for _, acl := range r.ACLs {
    fmt.Println(acl.Name, acl.Entries)
}
```

The [runnable example](./example/main.go) also reads the backend and its health probe.

```console
$ go run ./example
purge_ip [127.0.0.1 "192.0.2.0"/24]
origin example.org
/health 5s
```

### Struct tags

| Tag | Destination |
| --- | --- |
| `vcl:"backend,block"` | A struct or struct pointer. Use a slice of either for repeated blocks. |
| `vcl:".probe,block"` | A nested object. An absent pointer block stays nil. |
| `vcl:",label"` | A block label. Multiple label fields are filled in declaration order. |
| `vcl:".host"` or `vcl:".host,attr"` | An attribute. Keep its leading dot. Use the quoted key's contents for a table entry. |
| `vcl:",flat"` | A slice of unnamed entries, such as ACL addresses or director members. |
| `vcl:",comment"` | A slice of comment strings without delimiters. |
| `vcl:",body"` | The original text between the block's braces, including whitespace and comments. |
| `vcl:"-"` | Leave the field unchanged, like an untagged field. |

### Decode into a map

```go
var config map[string]any
if errs := vcl.Decode(data, &config); len(errs) > 0 {
    log.Fatal(errs)
}
fmt.Println(config["acl"]) // map[purge_ip:[127.0.0.1 "192.0.2.0"/24]]
```

Each block type and label adds a map key. For example, the host above is stored under
`backend` → `origin` → `host`. Attribute keys lose their leading dot. Table keys stay
intact. Unnamed entries form a `[]any`. In a block that also contains named settings,
the empty key `""` holds those entries.

### Scope and errors

* `Decode` reads `acl`, `backend`, `probe`, `director`, `table`, and `sub` declarations.
  It recognizes common runtime statements such as `if`, `set`, `call`, and `return`.
  Use `vcl:",body"` to inspect a subroutine. The decoder never executes VCL or loads
  files referenced by `import` or `include`.
* Map values use `int64`, `float64`, `bool`, and `string` for scalars. Identifiers,
  durations, and percentages stay strings. CIDR and negated ACL entries retain their
  quotes and operators. String contents retain percent escapes.
* Pass a non-nil pointer. On failure, `Decode` leaves the destination unchanged and
  returns the first syntax error with a line and byte column, or a list of field
  conversion errors. Unsupported syntax can produce an error. Successful decoding
  does not validate a configuration against a particular VCL engine.

## Releases

Release tags follow [Semantic Versioning 2.0.0](https://semver.org/).
See [CHANGELOGS.md](./CHANGELOGS.md).

## How to Contribute

Contributions are always welcome.

* Open an issue.
* Create a PR.

Before opening a PR, run:

```console
$ go test -race ./...
$ golangci-lint run
```

GitHub Actions are pinned in `.github/workflows/actions.lock`. If you change a `uses:` line in a workflow, run [`gh actions-lock`](https://github.com/github/gh-actions-lock) and commit the updated lockfile.

## License

go-vcl is released under the [Apache License 2.0](./LICENSE).
© 2019 KeisukeYamashita.

## Author

* [KeisukeYamashita](https://github.com/KeisukeYamashita)


<!-- badge links -->

[test]: https://github.com/KeisukeYamashita/go-vcl/actions/workflows/test.yml
[test-badge]: https://github.com/KeisukeYamashita/go-vcl/actions/workflows/test.yml/badge.svg

[lint]: https://github.com/KeisukeYamashita/go-vcl/actions/workflows/lint.yml
[lint-badge]: https://github.com/KeisukeYamashita/go-vcl/actions/workflows/lint.yml/badge.svg

[go-reference]: https://pkg.go.dev/github.com/KeisukeYamashita/go-vcl/vcl
[go-reference-badge]: https://pkg.go.dev/badge/github.com/KeisukeYamashita/go-vcl/vcl.svg

[go-report-card]: https://goreportcard.com/report/github.com/KeisukeYamashita/go-vcl
[go-report-card-badge]: https://goreportcard.com/badge/github.com/KeisukeYamashita/go-vcl

[license]: LICENSE
[license-badge]: https://img.shields.io/badge/license-Apache%202.0-blue.svg

[deepsource]: https://deepsource.io/gh/KeisukeYamashita/go-vcl/?ref=repository-badge
[deepsource-badge]: https://static.deepsource.io/deepsource-badge-light.svg
