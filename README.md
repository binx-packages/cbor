# cbor

CBOR ([RFC 8949](https://www.rfc-editor.org/rfc/rfc8949)) for [BinX](https://binx-lang.org): the binary cousin of JSON, read into a tree, walked, changed and written back. It's what WebAuthn passkeys, COSE signatures, security keys and many small devices speak.

```binx
import cbor

fn main() -> ! {
  let order = cbor.map().string("city", "Montréal").int("cents", 525).float("gst", 0.25).done()
  let data = order.encode()                                 // Bytes
  let back = cbor.decode(data)
  print((back.get("cents") ?? cbor.Null).as_int() ?? 0)     // 525
  print(back.diagnostic())                                  // {"city": "Montréal", "cents": 525, "gst": 0.25}
}
```

- **All of RFC 8949**: every major type, indefinite lengths, tags, floats of 16, 32 and 64 bits, whole numbers of any size. The 81 examples of its Appendix A read (and write) as printed there, and the 94 malformed ones of Appendix F are refused.
- **Deterministic encoding** (section 4.2.1, the same as CTAP2's canonical form), written and, when you ask, required when reading.
- **Safe on hostile input**: limits on depth, size, strings and items; a key written twice is refused; a few bytes can't announce a billion items. Failures are `Invalid` and say which byte.
- It has the feel of [jsonvalue](https://github.com/binx-packages/jsonvalue), and no dependencies.

## Installing

```sh
binx add github.com/binx-packages/cbor
```

## The value

`cbor.Value` is an enum:

| Case | Holds |
|---|---|
| `Null`, `Undefined`, `Bool(on)` | |
| `Whole(n)` | A whole number that fits an `Int` |
| `Huge(negative, bits)` | One from 2^63 to 2^64 - 1, or -2^64 to -2^63 - 1. Read it with `integer_text()` |
| `Real(x)` | A float. The width it was written with isn't kept |
| `Text(s)`, `Binary(data)` | Text, bytes |
| `Arr(list)`, `Dict(pairs)` | An array; a map, in order, whose keys can be any value |
| `Tag(number, content)` | A tag around a value |
| `Simple(code)` | An unassigned simple value |

## Reading

| Function | Gives |
|---|---|
| `cbor.decode(data) -> Value!` | The value in `data`, which must hold just one |
| `cbor.decode_with(data, options) -> Value!` | The same, with `Options` |
| `cbor.decode_first(data, at, options) -> Got!` | The value starting at byte `at` (`.value`), and where it ends (`.at`): for CBOR followed by something else, as in WebAuthn's authenticator data |
| `cbor.decode_sequence(data, options) -> List[Value]!` | Every value of a CBOR sequence ([RFC 8742](https://www.rfc-editor.org/rfc/rfc8742)) |
| `cbor.valid(data) -> Bool` | Whether `data` is one valid value |
| `cbor.from_hex(text) -> Bytes?` | Bytes from hex, spaces allowed, for tests |

```binx
let broken = cbor.decode(cbor.from_hex("a2 61 61 01 61 61 02") ?? data) catch e {
  print(e.message)          // byte 4: the key "a" is twice in one map
  cbor.Null
}
```

A failure is `Invalid`; its field `"offset"` holds the byte, from 0.

| `Options` setting | Default | Meaning |
|---|---|---|
| `duplicates` | `"error"` | A key written twice in one map: `"error"` refuses the data, `"last"` keeps the last value, `"first"` the first. Keys are compared by value: `1` written in one byte or in nine is the same key, `1` and `1.0` aren't |
| `max_depth` | `128` | Arrays, maps and tags inside each other at most this deep |
| `max_key_depth` | `4` | The same, for arrays, maps and tags used as map keys, which are slow to compare |
| `max_size` | `16777216` (16 MB) | The whole data at most this many bytes; `0`: no limit |
| `max_string` | `0` | One text or byte string at most this many bytes; `0`: no limit |
| `max_items` | `0` | One array or map at most this many items or pairs; `0`: no limit |
| `indefinite` | `true` | Accept indefinite lengths |
| `tags` | `true` | Accept tags |
| `deterministic` | `""` | `"bytewise"` accepts only the deterministic encoding (section 4.2.1, CTAP2), `"length_first"` the older order of RFC 7049; `""` any encoding |

What's inside a tag isn't checked while reading (tag 0 over a number is well-formed CBOR); `as_time`, `integer_text` and `as_embedded` check what they read.

## Reading a value as BinX

| `Value` method | Gives |
|---|---|
| `kind()` | `"null"`, `"undefined"`, `"boolean"`, `"integer"`, `"float"`, `"string"`, `"bytes"`, `"array"`, `"map"`, `"tag"` or `"simple"` |
| `is_null()`, `is_undefined()`, `is_bool()`, `is_integer()`, `is_float()`, `is_string()`, `is_bytes()`, `is_array()`, `is_map()`, `is_tag()` | Whether it's that kind |
| `as_bool() -> Bool?`, `as_string() -> String?`, `as_bytes() -> Bytes?` | |
| `as_int() -> Int?` | A whole number that fits; none for a float, even `1.0` |
| `as_float() -> Float?` | A float, or a whole number as the nearest one |
| `integer_text() -> String?` | A whole number of any size in decimal, tags 2 and 3 included (up to 1024 bytes) |
| `as_array() -> List[Value]?`, `as_map() -> Pairs?` | |
| `tag_number() -> Int?`, `tag_content() -> Value?`, `untagged() -> Value` | A tag's parts; the value without its tags |
| `as_time() -> time.Time?` | The moment in tag 0 or tag 1 |
| `as_embedded() -> Value!` | The CBOR held as bytes in tag 24 |
| `len()`, `keys()`, `items()` | An array's or a map's size, a map's keys, the items or values |
| `get(key)`, `get_int(key)`, `get_value(key)` `-> Value?` | A map's value for a text key, a whole-number key (COSE, CTAP), any key |
| `has(key) -> Bool` | Whether a map has the text key |
| `at(i) -> Value?` | An array's item from 0; `-1` is the last |

```binx
let key = cbor.decode(cbor.from_hex("a3 01 02 03 26 20 01") ?? data)
print("{key.diagnostic()} alg {(key.get_int(3) ?? cbor.Null).as_int() ?? 0}")   // {1: 2, 3: -7, -1: 1} alg -7
```

`Pairs` holds a map's `names` and `vals`, with `len()`, `find(key)`, `get(key)`, `key(i)`, `value(i)`, `set(key, v)`, `without(key)`, and `put(key, v)` and `add(key, v)` on a `var`.

## Making and changing values

| Function | Gives |
|---|---|
| `cbor.Null`, `cbor.Undefined`, `cbor.bool(b)`, `cbor.int(n)`, `cbor.float(x)`, `cbor.string(s)`, `cbor.bytes(b)` | |
| `cbor.integer(text) -> Value!` | A whole number of up to 2466 digits |
| `cbor.array(items)`, `cbor.strings(list_of_strings)` | Arrays |
| `cbor.empty_map()`, `cbor.map_of(keys, values) -> Value!` | Maps. `map_of` is the one for thousands of keys: builders and `with` copy what they add to |
| `cbor.map() -> MapBuilder` | `.value(key, v)`, `.string`, `.int`, `.float`, `.bool`, `.bytes`; with whole-number keys `.value_at(key, v)`, `.int_at`, `.string_at`, `.bytes_at`; any key `.pair(key, v)`; then `.done()` |
| `cbor.list() -> ArrayBuilder` | `.value(v)`, `.string`, `.int`, `.float`, `.bool`, `.bytes`, then `.done()` |
| `cbor.tag(number, v)`, `cbor.simple(code) -> Value!` | |
| `cbor.timestamp(t)`, `cbor.date_text(t)` | A `time.Time` as tag 1, tag 0 |
| `cbor.embedded(v)`, `cbor.self_described(v)` | `v` encoded inside tag 24; `v` in tag 55799 |
| `cbor.from(value: Json) -> Value` | Any BinX value: lists, maps, your own types |

| `Value` method | Gives a changed copy |
|---|---|
| `with(key, v)`, `with_int(key, v)`, `with_value(key, v)` | A map with the key set |
| `without(key: Value)` | A map without the key |
| `push(v)` | An array with `v` at the end |

Your own types go through their JSON form, both ways:

```binx
let typed = cbor.from(Order(id: 7, city: "Québec", lines: [Line("chocolatine", 375)]))
print(typed.diagnostic())   // {"id": 7, "city": "Québec", "lines": [{"item": "chocolatine", "cents": 375}]}
let again: Order? = json.decode(cbor.decode(typed.encode()).to_json())
print((again ?? Order(0, "", [])).city)   // Québec
```

## Writing

| Function | Gives |
|---|---|
| `v.encode()`, `cbor.encode(v) -> Bytes` | Shortest numbers, lengths and floats; map keys in their own order |
| `v.encode_deterministic() -> Bytes` | The same with sorted keys: one encoding per value, to sign, hash or compare |
| `cbor.encode_with(v, options)`, `cbor.encode_sequence(items, options)` | With `EncodeOptions`; several values one after the other |
| `cbor.start_array()`, `start_map()`, `start_text()`, `start_bytes()`, `end_indefinite()` | The first and last byte of something of indefinite length, to send items as they come |
| `v.diagnostic()` | The value for people, as section 8 writes it: `{1: h'0102'}` |
| `v.to_json()` | JSON text, as section 6.1 advises: bytes as base64url (or as tags 21 to 23 ask) |
| `v.equals(other)`, `cbor.equal(a, b)` | The same value, maps in any order |

| `EncodeOptions` setting | Default | Meaning |
|---|---|---|
| `sort` | `""` | `"bytewise"` sorts map keys as section 4.2.1, `"length_first"` as RFC 7049 |
| `wide_floats` | `false` | Every float in 64 bits |

```binx
let a = cbor.map().int("qty", 2).int("id", 1).done()
let b = cbor.map().int("id", 1).int("qty", 2).done()
print("{a.encode() == b.encode()} {a.encode_deterministic() == b.encode_deterministic()} {a.equals(b)}")   // false true true
```

`examples/montreal.bx` runs every example above: `cd examples && binx run montreal.bx`.

## Tested against

Besides the RFC's examples: 60,000 random values and damaged ones, read and written again, against Python's [cbor2](https://github.com/agronholm/cbor2) 6.3. Every answer was the same, except where cbor2 checks what's inside tags such as dates and this package leaves it to `as_time`, and that cbor2 accepts a key written twice.

## Speed

The same work in BinX and in Go 1.25 with [ugorji/go/codec](https://github.com/ugorji/go) 1.3.2 into `any`, on `bench/orders.cbor`: 156 KB of made-up café orders (`bench/make_input.py`). ugorji doesn't look for keys written twice; cbor does. `binx bench` runs `bench/cbor_bench.bx`; `cd bench/go && go test -bench .` runs the Go side. Apple M1, shared with other work at the time.

| Benchmark | BinX | BinX `--unchecked` | Go, ugorji |
|---|---|---|---|
| read the file only | 0.03 ms | 0.02 ms | 0.04 ms |
| decode | 5.7 ms | 5.7 ms | 4.8 ms |
| decode, then encode | 7.9 ms | 7.8 ms | 6.2 ms |
| decode, then encode deterministic | 13.6 ms | 13.5 ms | 9.0 ms |
| a passkey's public key, 1000 times | 1.75 ms | 1.72 ms | 1.90 ms |

## Not here

- Decoding straight into your own type: it goes through JSON text, so bytes arrive as base64url text.
- Reading from a stream as it arrives: collect the bytes first. (Writing one is possible, with `start_array` and the rest.)
- The width a float was written with, NaN's payload bits, and whether a length was indefinite: a `Value` doesn't keep them.
- Decimal fractions and bigfloats (tags 4 and 5) are plain tags over their two numbers.

## License

Apache-2.0: see [LICENSE](LICENSE). The RFC's examples: see [NOTICE](NOTICE).
