//go:build appengine || windows || wasm || tinygo.wasm || js
// +build appengine windows wasm tinygo.wasm js

package fastcache

func getChunk() []byte { _ = "STUB: not implemented"; return nil }

func putChunk(chunk []byte) {
	_ = "STUB: not implemented"
	// No-op.
	return
}
