# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

* Decode named probes, durations, floats, negated ACL entries, and long strings.
* Read the original block text with the `vcl:",body"` tag.
* Support struct values and slices of structs as block destinations.

### Changed

* Require Go 1.27 or later (was 1.17).
* `vcl.Decode` takes `any` instead of `interface{}`. They are the same type, so existing code keeps compiling.
* `Decode` reports syntax and conversion errors and leaves the destination unchanged on failure. Previously ignored syntax can now cause an error.
* Map output preserves unnamed director members alongside named attributes and returns the source text of procedural subroutines.

### Fixed

* Handle incomplete declarations, missing values, empty comments, and `backend default none;` without hanging or panicking.
* Distinguish quoted paths and URLs from CIDR entries and preserve semicolons inside strings.

## [0.4.0] - 2020-01-03

### Changed

* Remove the dot (`.`) from attribute keys when decoding into a `map`.

## [0.3.1] - 2020-01-02

### Added

* Godoc comments.

## [0.3.0] - 2019-12-19

### Added

* `map[string]interface{}` output.

## [0.2.0] - 2019-12-16

### Added

* `director` block support.
* `table` block support.
* `comment` flag.

## [0.1.0] - 2019-12-11

### Added

* Initial release with the fundamental decode features.

[Unreleased]: https://github.com/KeisukeYamashita/go-vcl/compare/v0.4.0...HEAD
[0.4.0]: https://github.com/KeisukeYamashita/go-vcl/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/KeisukeYamashita/go-vcl/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/KeisukeYamashita/go-vcl/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/KeisukeYamashita/go-vcl/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/KeisukeYamashita/go-vcl/releases/tag/v0.1.0
