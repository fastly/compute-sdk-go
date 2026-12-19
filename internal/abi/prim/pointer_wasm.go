//go:build wasm && !tinygo

package prim

import "unsafe"

// Pointer is the type of a pointer passed to a hostcall. With Go on
// GOARCH=wasm it is a uint32, as pointers are 8 bytes and the host expects 4.
type Pointer[_ any] uint32

// ToPointer turns an arbitrary pointer into a Pointer
func ToPointer[T any](ptr *T) Pointer[T] {
	return Pointer[T](uintptr(unsafe.Pointer(ptr)))
}

// NullChar8Pointer makes a null pointer to a byte buffer.
func NullChar8Pointer() Pointer[Char8] {
	return Pointer[Char8](uintptr(unsafe.Pointer(nil)))
}

func sliceDataPointer(b []byte) Pointer[U8] {
	return Pointer[U8](uintptr(unsafe.Pointer(unsafe.SliceData(b))))
}

func bytePointer[T any](p Pointer[T]) *byte {
	// Widen to 8 bytes before reinterpreting, as go vet flags uintptr to unsafe.Pointer.
	u := uintptr(p)
	return *(**byte)(unsafe.Pointer(&u))
}

// The host expects 4-byte pointers.
var _ [4 - unsafe.Sizeof(Pointer[U8](0))]struct{}
var _ [unsafe.Sizeof(Pointer[U8](0)) - 4]struct{}
