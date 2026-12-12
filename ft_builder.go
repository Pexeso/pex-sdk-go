// Copyright 2026 Pexeso Inc. All rights reserved.

package pex

// #include <stdlib.h>
// #include <pex/sdk/lock.h>
// #include <pex/sdk/ft_builder.h>
import "C"
import (
	"unsafe"
)

// FingerprintBuilder builds a Fingerprint from raw, already computed
// fingerprint bytes, e.g. ones extracted from an existing fingerprint, without
// fingerprinting media. The SDK validates the bytes and reads their duration
// and version when Build is called. Create one with a client's
// NewFingerprintBuilder.
type FingerprintBuilder struct {
	fts                  map[FingerprintType][]byte
	sourceMediaHash      string
	sourceMediaSizeBytes int64
}

// NewFingerprintBuilder returns an empty FingerprintBuilder. Its Build
// method must only be called while the client is open.
func (x *fingerprinter) NewFingerprintBuilder() *FingerprintBuilder {
	return &FingerprintBuilder{
		fts: make(map[FingerprintType][]byte),
	}
}

// SetFingerprint sets the raw fingerprint bytes of a single fingerprint type:
// FingerprintTypeAudio, FingerprintTypeVideo, FingerprintTypeMelody or
// FingerprintTypePhonetic.
func (x *FingerprintBuilder) SetFingerprint(typ FingerprintType, data []byte) *FingerprintBuilder {
	x.fts[typ] = data
	return x
}

// SetSourceMediaHash sets the hexadecimal MD5 hash of the source media.
func (x *FingerprintBuilder) SetSourceMediaHash(hash string) *FingerprintBuilder {
	x.sourceMediaHash = hash
	return x
}

// SetSourceMediaSizeBytes sets the size of the source media in bytes.
func (x *FingerprintBuilder) SetSourceMediaSizeBytes(size int64) *FingerprintBuilder {
	x.sourceMediaSizeBytes = size
	return x
}

// Build returns the Fingerprint, which can be used like one returned by
// FingerprintFile. It fails with StatusInvalidInput if any of the
// fingerprint bytes or types are invalid.
func (x *FingerprintBuilder) Build() (*Fingerprint, error) {
	for typ := range x.fts {
		switch typ {
		case FingerprintTypeAudio, FingerprintTypeVideo, FingerprintTypeMelody, FingerprintTypePhonetic:
		default:
			return nil, &Error{Code: StatusInvalidInput, Message: "unsupported fingerprint type: " + typ.String()}
		}
	}

	C.Pex_Lock()
	defer C.Pex_Unlock()

	b := C.Pex_FTBuilder_New()
	if b == nil {
		panic("out of memory")
	}
	defer C.Pex_FTBuilder_Delete(&b)

	status := C.Pex_Status_New()
	if status == nil {
		panic("out of memory")
	}
	defer C.Pex_Status_Delete(&status)

	for _, typ := range []FingerprintType{
		FingerprintTypeAudio,
		FingerprintTypeVideo,
		FingerprintTypeMelody,
		FingerprintTypePhonetic,
	} {
		data, ok := x.fts[typ]
		if !ok {
			continue
		}
		var ptr unsafe.Pointer
		if len(data) > 0 {
			ptr = C.CBytes(data)
			defer C.free(ptr)
		}
		C.Pex_FTBuilder_SetFingerprint(b, C.int(typ), ptr, C.size_t(len(data)), status)
		if err := statusToError(status); err != nil {
			return nil, err
		}
	}

	if x.sourceMediaHash != "" {
		cHash := C.CString(x.sourceMediaHash)
		defer C.free(unsafe.Pointer(cHash))
		C.Pex_FTBuilder_SetSourceMediaHash(b, cHash)
	}
	C.Pex_FTBuilder_SetSourceMediaSizeBytes(b, C.int64_t(x.sourceMediaSizeBytes))

	ft := C.Pex_Buffer_New()
	if ft == nil {
		panic("out of memory")
	}
	defer C.Pex_Buffer_Delete(&ft)

	C.Pex_FTBuilder_Build(b, ft, status)
	if err := statusToError(status); err != nil {
		return nil, err
	}

	data := C.Pex_Buffer_GetData(ft)
	size := C.int(C.Pex_Buffer_GetSize(ft))
	return &Fingerprint{
		b: C.GoBytes(data, size),
	}, nil
}
