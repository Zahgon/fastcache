//go:build !appengine && !windows && !wasm && !tinygo.wasm && !js
// +build !appengine,!windows,!wasm,!tinygo.wasm,!js

package fastcache

import (
	"sync"
)

const chunksPerAlloc = 1024

var (
	freeChunks     []*[chunkSize]byte
	freeChunksLock sync.Mutex
)

func getChunk() []byte { _ = "STUB: not implemented"; return nil }

// Allocate offheap memory, so GOGC won't take into account cache size.
// This should reduce free memory waste.

func putChunk(chunk []byte) { _ = "STUB: not implemented"; return }
