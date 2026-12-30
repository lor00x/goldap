package message

import (
	"bytes"
	"fmt"
	"testing"
)

func TestParseTagAndLength(t *testing.T) {
	tests := []struct {
		name      string
		bytes     []byte
		offset    int
		wantTag   TagAndLength
		wantOff   int
		expectErr string
	}{
		{
			name:   "Short length, Universal, Primitive, Integer",
			bytes:  []byte{0x02, 0x01, 0x05},
			offset: 0,
			wantTag: TagAndLength{
				Class:      0, // Universal
				IsCompound: false,
				Tag:        2, // INTEGER
				Length:     1,
			},
			wantOff: 2,
		},
		{
			name:   "Short length, Application, Compound, Tag 0",
			bytes:  []byte{0x60, 0x07},
			offset: 0,
			wantTag: TagAndLength{
				Class:      1, // Application
				IsCompound: true,
				Tag:        0,
				Length:     7,
			},
			wantOff: 2,
		},
		{
			name:   "Long form tag (31), length 1",
			bytes:  []byte{0x1f, 0x1f, 0x01},
			offset: 0,
			wantTag: TagAndLength{
				Class:      0,
				IsCompound: false,
				Tag:        31,
				Length:     1,
			},
			wantOff: 3,
		},
		{
			name:   "Long length (2 bytes)",
			bytes:  []byte{0x30, 0x82, 0x01, 0x01},
			offset: 0,
			wantTag: TagAndLength{
				Class:      0,
				IsCompound: true,
				Tag:        16, // SEQUENCE
				Length:     257,
			},
			wantOff: 4,
		},
		{
			name:      "Error: indefinite length (not DER)",
			bytes:     []byte{0x30, 0x80},
			offset:    0,
			expectErr: "asn1: syntax error: indefinite length found (not DER)",
		},
		{
			name:      "Error: superfluous leading zeros in length",
			bytes:     []byte{0x30, 0x82, 0x00, 0x01},
			offset:    0,
			expectErr: "asn1: structure error: superfluous leading zeros in length",
		},
		{
			name:      "Error: truncated length",
			bytes:     []byte{0x30, 0x82, 0x01},
			offset:    0,
			expectErr: "asn1: syntax error: truncated tag or length",
		},
		{
			name:   "Offset start",
			bytes:  []byte{0xff, 0x02, 0x01, 0x05},
			offset: 1,
			wantTag: TagAndLength{
				Class:      0,
				IsCompound: false,
				Tag:        2,
				Length:     1,
			},
			wantOff: 3,
		},
		{
			name:      "Error: length too large",
			bytes:     []byte{0x30, 0x84, 0x80, 0x00, 0x00, 0x00},
			offset:    0,
			expectErr: "asn1: structure error: length too large",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotTag, gotOff, err := ParseTagAndLength(tt.bytes, tt.offset)
			if tt.expectErr != "" {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if err.Error() != tt.expectErr {
					t.Errorf("expected error %q, got %q", tt.expectErr, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if gotOff != tt.wantOff {
				t.Errorf("offset: got %d, want %d", gotOff, tt.wantOff)
			}

			if gotTag.Class != tt.wantTag.Class ||
				gotTag.IsCompound != tt.wantTag.IsCompound ||
				gotTag.Tag != tt.wantTag.Tag ||
				gotTag.Length != tt.wantTag.Length {
				t.Errorf("tag: got %+v, want %+v", gotTag, tt.wantTag)
			}
		})
	}
}

func TestInt64Encoding(t *testing.T) {
	tests := []struct {
		val      int64
		wantSize int
		wantHex  []byte
	}{
		{0, 1, []byte{0x00}},
		{127, 1, []byte{0x7f}},
		{128, 2, []byte{0x00, 0x80}},
		{255, 2, []byte{0x00, 0xff}},
		{256, 2, []byte{0x01, 0x00}},
		{-1, 1, []byte{0xff}},
		{-128, 1, []byte{0x80}},
		{-129, 2, []byte{0xff, 0x7f}},
		{12345, 2, []byte{0x30, 0x39}},
		{-12345, 2, []byte{0xcf, 0xc7}},
		{50000, 3, []byte{0x00, 0xc3, 0x50}},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("val_%d", tt.val), func(t *testing.T) {
			// Test size
			gotSize := sizeInt64(tt.val)
			if gotSize != tt.wantSize {
				t.Errorf("sizeInt64(%d): got %d, want %d", tt.val, gotSize, tt.wantSize)
			}

			// Test write
			b := NewBytes(gotSize, make([]byte, gotSize))
			written := writeInt64(b, tt.val)
			if written != tt.wantSize {
				t.Errorf("writeInt64(%d) return size: got %d, want %d", tt.val, written, tt.wantSize)
			}
			if !bytes.Equal(b.Bytes(), tt.wantHex) {
				t.Errorf("writeInt64(%d) bytes: got %x, want %x", tt.val, b.Bytes(), tt.wantHex)
			}

			// Test round-trip
			back, err := parseInt64(b.Bytes())
			if err != nil {
				t.Errorf("parseInt64 after write(%d): %v", tt.val, err)
			}
			if back != tt.val {
				t.Errorf("round-trip failed for %d: got %d", tt.val, back)
			}
		})
	}
}
