package message

import (
	"fmt"
	"math"
	"testing"
)

func TestMessageIDEncoding(t *testing.T) {
	tests := []struct {
		id int
	}{
		{0},
		{1},
		{127},
		{128},
		{255},
		{256},
		{16383},
		{16384},
		{65535},
		{65536},
		{math.MaxInt32},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("MessageID_%d", tt.id), func(t *testing.T) {
			m := NewLDAPMessageWithProtocolOp(UnbindRequest{})
			m.SetMessageID(tt.id)

			// Test marshalling
			buf, err := m.Write()
			if err != nil {
				t.Fatalf("marshalling failed for ID %d: %v", tt.id, err)
			}

			// Test unmarshalling
			ret, err := ReadLDAPMessage(NewBytes(0, buf.Bytes()))
			if err != nil {
				t.Fatalf("unmarshalling failed for ID %d: %v", tt.id, err)
			}

			if _, ok := ret.ProtocolOp().(UnbindRequest); !ok {
				t.Errorf("expected UnbindRequest, got %T", ret.ProtocolOp())
			}

			if int(ret.MessageID()) != tt.id {
				t.Errorf("expected MessageID %d, got %d", tt.id, ret.MessageID())
			}
		})
	}
}
