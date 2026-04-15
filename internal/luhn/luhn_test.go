package luhn_test

import (
	"testing"

	"gophermart/internal/luhn"

	"github.com/stretchr/testify/assert"
)

func TestValid(t *testing.T) {
	tests := []struct {
		name   string
		number string
		want   bool
	}{
		{name: "empty", number: "", want: false},
		{name: "letters", number: "abc", want: false},
		{name: "known valid", number: "79927398713", want: true},
		{name: "spec example", number: "12345678903", want: true},
		{name: "single digit", number: "0", want: true},
		{name: "invalid checksum", number: "79927398710", want: false},
		{name: "spaces trimmed valid", number: "  79927398713  ", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, luhn.Valid(tt.number))
		})
	}
}
