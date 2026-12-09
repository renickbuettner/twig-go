# Third-party notices

The static library shipped with twig-go (`libtwig_ffi.a`) is built from `twig-rs` (git submodule
`third_party/twig-rs`), the FFI crate in `ffi/`, and the Rust crates below. twig-go itself is MIT
licensed (see `LICENSE`).

## Rust crates linked into `libtwig_ffi.a`

All of them are used under their MIT (or MIT-compatible) option; the Apache-2.0 alternative of the
dual-licensed ones is not elected here.

| Crate | Licence (elected) | Source |
| --- | --- | --- |
| `serde_json`, `serde_core` | MIT | https://github.com/serde-rs/json, https://github.com/serde-rs/serde |
| `indexmap`, `equivalent` | MIT | https://github.com/indexmap-rs/indexmap, https://github.com/indexmap-rs/equivalent |
| `hashbrown` | MIT | https://github.com/rust-lang/hashbrown |
| `itoa`, `zmij` | MIT | https://github.com/dtolnay/itoa, https://github.com/dtolnay/zmij |
| `memchr` | MIT | https://github.com/BurntSushi/memchr |
| `foldhash` | Zlib | https://github.com/orlp/foldhash (text below, in the twig-rs notices) |

```
MIT License

Copyright (c) the authors of the crates listed above (see each crate's repository for the
individual copyright lines: David Tolnay, Erick Tryzelaar, Andrew Gallant, the indexmap and
hashbrown developers, and others)

Permission is hereby granted, free of charge, to any person obtaining a copy of this software and
associated documentation files (the "Software"), to deal in the Software without restriction,
including without limitation the rights to use, copy, modify, merge, publish, distribute,
sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or
substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT
NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND
NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES
OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN
CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
```

# Notices of twig-rs (reproduced from `third_party/twig-rs/THIRD_PARTY_NOTICES.md`)

### Twig (BSD-3-Clause)

twig-rs is an independent re-implementation of the Twig template language. It is **not** a
derivative of Twig's PHP code at run time, but it is built against it and reproduces parts of it:

- the behaviour, error messages, deprecation texts, tables and test cases ported from
  [Twig 3.31.1](https://github.com/twigphp/Twig) (the integration fixtures under
  `tests/Fixtures`, the PHPUnit tests, and the lookup tables in the escaper, date and
  `format` code);
- golden files in `conformance/golden/`, generated against the PHP reference implementation over
  templates and data derived from those fixtures;
- the `vendor/twig` git submodule, which carries Twig's own `LICENSE` and is only used to run the
  conformance suite (it is not part of any build artefact).

Twig is distributed under the following licence:

```
Copyright (c) 2009-present by the Twig Team.

All rights reserved.

Redistribution and use in source and binary forms, with or without modification,
are permitted provided that the following conditions are met:

    * Redistributions of source code must retain the above copyright notice,
      this list of conditions and the following disclaimer.
    * Redistributions in binary form must reproduce the above copyright notice,
      this list of conditions and the following disclaimer in the documentation
      and/or other materials provided with the distribution.
    * Neither the name of Twig nor the names of its contributors
      may be used to endorse or promote products derived from this software
      without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT OWNER OR
CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL,
EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO,
PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR
PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF
LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING
NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS
SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

"Twig" is a trademark of its owners; twig-rs is not affiliated with or endorsed by the Twig
team or SensioLabs.

### Rust dependencies

The core crate (`twig-rs`) and its proc-macro crate (`twig-embed`) have **zero external
third-party dependencies** in both default and `--all-features` builds.

Optional and internal workspace crates use the following third-party crates (transitive
dependencies carry their own notices; `cargo tree` and `cargo metadata` list them):

| Crate | Workspace member | Licence | Used for |
| --- | --- | --- | --- |
| `encoding_rs` | `twig-encoding` (optional extension) | (Apache-2.0 OR MIT) AND BSD-3-Clause | WHATWG charset decoding/encoding and `convert_encoding` |
| `jiff-tzdb` | `twig-wasm` (feature `tzdb`), `twig-tzpack` | Unlicense OR MIT | Bundled IANA TZif data for WASM builds without `/usr/share/zoneinfo` |
| `serde_json` | `twig-conformance` (internal) | MIT OR Apache-2.0 | Conformance fixture harness |
| `regex` | `twig-conformance` (internal) | MIT OR Apache-2.0 | Conformance fixture harness |

### Code derived from third-party hash functions

`crates/twig/src/hash/` contains two in-house implementations that follow published designs. No source file
of the projects below is copied; the structure and constants are reimplemented, and the notices are kept
because the designs and test vectors are theirs.

### foldhash (Zlib) -- `hash/fold.rs`

The hasher behind `Array` is structurally derived from [`foldhash`](https://github.com/orlp/foldhash) by
Orson Peters (128-bit sponge for integer writes, folded multiply as mixing step, length-dependent short
path, two-lane long path, and the cfg split between a 128-bit product and a 32-bit approximation). It is
not byte-compatible with it. foldhash is distributed under the Zlib licence:

```
Copyright (c) 2024 Orson Peters

This software is provided 'as-is', without any express or implied warranty. In
no event will the authors be held liable for any damages arising from the use of
this software.

Permission is granted to anyone to use this software for any purpose, including
commercial applications, and to alter it and redistribute it freely, subject to
the following restrictions:

1. The origin of this software must not be misrepresented; you must not claim
   that you wrote the original software. If you use this software in a product,
   an acknowledgment in the product documentation would be appreciated but is
   not required.

2. Altered source versions must be plainly marked as such, and must not be
   misrepresented as being the original software.

3. This notice may not be removed or altered from any source distribution.
```

### xxHash (BSD-2-Clause) and xxhash-rust (BSL-1.0) -- `hash/xxh3/`

The scalar XXH3 port (64 and 128 bit, default secret) follows the algorithm, constants and default secret of
[xxHash](https://github.com/Cyan4973/xxHash) by Yann Collet (BSD-2-Clause), and was checked against, and its
test vectors generated with, [`xxhash-rust`](https://github.com/DoumanAsh/xxhash-rust) by Douman (BSL-1.0).
The xxHash licence:

```
xxHash Library
Copyright (c) 2012-2021 Yann Collet
All rights reserved.

Redistribution and use in source and binary forms, with or without modification,
are permitted provided that the following conditions are met:

* Redistributions of source code must retain the above copyright notice, this
  list of conditions and the following disclaimer.

* Redistributions in binary form must reproduce the above copyright notice, this
  list of conditions and the following disclaimer in the documentation and/or
  other materials provided with the distribution.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS" AND
ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR
ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES
(INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON
ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS
SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

`xxhash-rust` is Boost Software License 1.0 (https://www.boost.org/LICENSE_1_0.txt); it is not a dependency
of any build and no code of it is included.
