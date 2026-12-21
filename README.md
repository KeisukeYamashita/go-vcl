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

### Decode

Let's say you have a VCL file.

```vcl
acl purge_ip {
    "localhost";
    "127.0.0.1";
}
```

Define Go structs that describe which VCL blocks and attributes you want to retrieve.

```go
type Root struct {
    ACLs []*ACL `vcl:"acl,block"`
}

type ACL struct {
    Type      string   `vcl:"type,label"`
    Endpoints []string `vcl:",flat"`
}
```

Then decode it like this. `Decode` returns every error it found as a `[]error`.

```go
var r Root
if errs := vcl.Decode(b, &r); len(errs) > 0 {
    log.Fatal(errs)
}
fmt.Println(r.ACLs[0].Type)
fmt.Println(r.ACLs[0].Endpoints)
```

```console
$ go run main.go
purge_ip
[localhost 127.0.0.1]
```

A runnable version is in [`example/`](./example).

## Supported tags

I am not a VCL master, so some VCL features may not be supported yet.

These are the struct tags you can use.

* `block`: A block such as `acl`, `sub`, etc.
* `label`: The label of a block.
* `flat`: Expressions in a block, such as the entries of an `acl`.
* `comment`: Comments.
* `attr`: (Default) An attribute of a block.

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
