package message

import (
	"reflect"
	"testing"
)

func Test_readTaggedMatchingRuleAssertion(t *testing.T) {
	matchingRule := MatchingRuleId("2.5.13.5")
	attrType := AttributeDescription("cn")
	matchValue := AssertionValue("John")

	tests := []struct {
		name    string
		bytes   Bytes
		class   int
		tag     int
		want    MatchingRuleAssertion
		wantErr bool
	}{
		{
			name: "All fields present",
			bytes: Bytes{
				bytes: []byte{
					0xa9, 0x17, // [CONTEXT SPECIFIC 9] COMPOUND, Length 23
					0x81, 0x08, '2', '.', '5', '.', '1', '3', '.', '5', // matchingRule [1] (10 bytes)
					0x82, 0x02, 'c', 'n', // type [2] (4 bytes)
					0x83, 0x04, 'J', 'o', 'h', 'n', // matchValue [3] (6 bytes)
					0x84, 0x01, 0xff, // dnAttributes [4] TRUE (3 bytes)
				},
			},
			class: classContextSpecific,
			tag:   9,
			want: MatchingRuleAssertion{
				matchingRule: &matchingRule,
				type_:        &attrType,
				matchValue:   matchValue,
				dnAttributes: BOOLEAN(true),
			},
		},
		{
			name: "Only matchValue (mandatory)",
			bytes: Bytes{
				bytes: []byte{
					0xa9, 0x06, // [CONTEXT SPECIFIC 9] COMPOUND, Length 6
					0x83, 0x04, 'J', 'o', 'h', 'n', // matchValue [3] (6 bytes)
				},
			},
			class: classContextSpecific,
			tag:   9,
			want: MatchingRuleAssertion{
				matchValue: matchValue,
			},
		},
		{
			name: "MatchingRule and matchValue",
			bytes: Bytes{
				bytes: []byte{
					0xa9, 0x10, // [CONTEXT SPECIFIC 9] COMPOUND, Length 16
					0x81, 0x08, '2', '.', '5', '.', '1', '3', '.', '5', // matchingRule [1] (10 bytes)
					0x83, 0x04, 'J', 'o', 'h', 'n', // matchValue [3] (6 bytes)
					// Total = 10 + 6 = 16. Correct.
				},
			},
			class: classContextSpecific,
			tag:   9,
			want: MatchingRuleAssertion{
				matchingRule: &matchingRule,
				matchValue:   matchValue,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := readTaggedMatchingRuleAssertion(&tt.bytes, tt.class, tt.tag)
			if (err != nil) != tt.wantErr {
				t.Errorf("readTaggedMatchingRuleAssertion() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("readTaggedMatchingRuleAssertion() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
