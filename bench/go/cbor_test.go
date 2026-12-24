// The Go side of cbor_bench.bx: github.com/ugorji/go/codec, into `any`. It
// doesn't look for duplicate keys, which cbor.bx does.
//
//	go test -bench . -benchtime 2s
package cborbench

import (
	"os"
	"testing"

	"github.com/ugorji/go/codec"
)

func read(name string) []byte {
	b, _ := os.ReadFile("../" + name)
	return b
}

var plain codec.CborHandle
var canon = codec.CborHandle{BasicHandle: codec.BasicHandle{EncodeOptions: codec.EncodeOptions{Canonical: true}}}

func encode(v any, h *codec.CborHandle) []byte {
	var out []byte
	codec.NewEncoderBytes(&out, h).MustEncode(v)
	return out
}

func decode(b *testing.B, name string) any {
	var v any
	if err := codec.NewDecoderBytes(read(name), &plain).Decode(&v); err != nil {
		b.Fatal(err)
	}
	return v
}

func BenchmarkReadOnly(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = read("orders.cbor")
	}
}

func BenchmarkDecode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = decode(b, "orders.cbor")
	}
}

func BenchmarkDecodeEncode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = encode(decode(b, "orders.cbor"), &plain)
	}
}

func BenchmarkDecodeEncodeDeterministic(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = encode(decode(b, "orders.cbor"), &canon)
	}
}

// A passkey's public key, 1000 times.
func BenchmarkCoseKey(b *testing.B) {
	key := read("cose_key.cbor")
	for i := 0; i < b.N; i++ {
		for j := 0; j < 1000; j++ {
			var v any
			codec.NewDecoderBytes(key, &plain).MustDecode(&v)
		}
	}
}
