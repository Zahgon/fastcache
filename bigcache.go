package fastcache

import (
	"sync"
)

// maxSubvalueLen is the maximum size of subvalue chunk.
//
// - 16 bytes are for subkey encoding
// - 4 bytes are for len(key)+len(value) encoding inside fastcache
// - 1 byte is implementation detail of fastcache
const maxSubvalueLen = chunkSize - 16 - 4 - 1

// maxKeyLen is the maximum size of key.
//
// - 16 bytes are for (hash + valueLen)
// - 4 bytes are for len(key)+len(subkey)
// - 1 byte is implementation detail of fastcache
const maxKeyLen = chunkSize - 16 - 4 - 1

// SetBig sets (k, v) to c where len(v) may exceed 64KB.
//
// GetBig must be used for reading stored values.
//
// The stored entry may be evicted at any time either due to cache
// overflow or due to unlikely hash collision.
// Pass higher maxBytes value to New if the added items disappear
// frequently.
//
// It is safe to store entries smaller than 64KB with SetBig.
//
// k and v contents may be modified after returning from SetBig.
func (c *Cache) SetBig(k, v []byte) { _ = "STUB: not implemented"; return }

// Split v into chunks with up to 64Kb each.

// Write metavalue, which consists of valueHash and valueLen.

// GetBig searches for the value for the given k, appends it to dst
// and returns the result.
//
// GetBig returns only values stored via SetBig. It doesn't work
// with values stored via other methods.
//
// k contents may be modified after returning from GetBig.
func (c *Cache) GetBig(dst, k []byte) (r []byte) { _ = "STUB: not implemented"; return nil }

// Guarantee that if the caller provided nil and this is a cache miss that
// the caller can accurately test for a cache miss with `if r == nil`.

// Read and parse metavalue

// Nothing found.

// Collect result from chunks.

// Cannot find subvalue

// Verify the obtained value.

func getSubkeyBuf() *bytesBuf { _ = "STUB: not implemented"; return nil }

func putSubkeyBuf(bb *bytesBuf) { _ = "STUB: not implemented"; return }

var subkeyPool sync.Pool

type bytesBuf struct {
	B []byte
}

func marshalUint64(dst []byte, u uint64) []byte { _ = "STUB: not implemented"; return nil }

func unmarshalUint64(src []byte) uint64 { _ = "STUB: not implemented"; return 0 }
