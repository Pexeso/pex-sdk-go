package pex

import (
	"errors"
	"testing"
)

// Only cases rejected before calling into the native library, which needs an
// initialized client.
func TestFingerprintBuilderUnsupportedType(t *testing.T) {
	for name, typ := range map[string]FingerprintType{
		"combined":       FingerprintTypeAll,
		"classification": FingerprintTypeClassification,
		"zero":           0,
	} {
		t.Run(name, func(t *testing.T) {
			b := (&fingerprinter{}).NewFingerprintBuilder()
			_, err := b.SetFingerprint(typ, []byte{1}).Build()
			var pexErr *Error
			if !errors.As(err, &pexErr) || pexErr.Code != StatusInvalidInput {
				t.Fatalf("got %v, want StatusInvalidInput", err)
			}
		})
	}
}
