package server

import (
	"reflect"
	"testing"
)

func TestDecodeTimerDay(t *testing.T) {
	cases := []struct {
		raw  string
		want []Slot
	}{
		{"00:00;-:-;-:-;-:-;-:-;-:-", []Slot{{"00:00", "24:00"}}},
		{"06:00;22:00;-:-;-:-;-:-;-:-", []Slot{{"06:00", "22:00"}}},
		{"06:00;12:00;13:00;-:-;-:-;-:-", []Slot{{"06:00", "12:00"}, {"13:00", "24:00"}}},
		{"-:-;-:-;-:-;-:-;-:-;-:-", []Slot{}},
	}
	for _, c := range cases {
		got, err := decodeTimerDay(c.raw)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: got %v, %v; want %v", c.raw, got, err, c.want)
		}
	}
}
