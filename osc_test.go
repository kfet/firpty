package firpty

import (
	"fmt"
	"reflect"
	"testing"
)

func TestScreen_OSC7577_Terminators(t *testing.T) {
	s := NewScreen(5, 40)
	_, _ = s.Write([]byte("hi\x1b]7577;a;b\x07 there\x1b]7577;c\x1b\\!\x1b]2;title\x07"))
	if got := s.OSC(); !reflect.DeepEqual(got, []string{"7577;a;b", "7577;c"}) {
		t.Fatalf("osc %q", got)
	}
	if got := s.CaptureVisible(); got != "hi there!" {
		t.Fatalf("grid %q", got)
	}
	if got := s.TakeOSC(); len(got) != 2 {
		t.Fatalf("take %q", got)
	}
	if got := s.OSC(); len(got) != 0 {
		t.Fatalf("after clear %q", got)
	}
}

func TestScreen_SplitWrites(t *testing.T) {
	in := "x\x1b]7577;tok;state=1\x1b\\y\x1b[1;1Hz\x1b(Bw\x1b]7577;q\x07"
	for cut := 0; cut <= len(in); cut++ {
		s := NewScreen(5, 40)
		_, _ = s.Write([]byte(in[:cut]))
		n, _ := s.Write([]byte(in[cut:]))
		if n != len(in)-cut {
			t.Fatalf("cut %d: n=%d", cut, n)
		}
		if got := s.OSC(); !reflect.DeepEqual(got, []string{"7577;tok;state=1", "7577;q"}) {
			t.Fatalf("cut %d: osc %q", cut, got)
		}
		if got := s.CaptureVisible(); got != "zw" {
			t.Fatalf("cut %d: grid %q", cut, got)
		}
	}
	// byte at a time
	s := NewScreen(5, 40)
	for i := 0; i < len(in); i++ {
		_, _ = s.Write([]byte{in[i]})
	}
	if got := s.OSC(); len(got) != 2 {
		t.Fatalf("bytewise osc %q", got)
	}
}

func TestScreen_OSCBound(t *testing.T) {
	s := NewScreen(5, 40)
	for i := 0; i < MaxOSC+10; i++ {
		_, _ = s.Write([]byte(fmt.Sprintf("\x1b]7577;%d\x07", i)))
	}
	got := s.OSC()
	if len(got) != MaxOSC || got[0] != "7577;10" || got[MaxOSC-1] != fmt.Sprintf("7577;%d", MaxOSC+9) {
		t.Fatalf("bound: len=%d first=%q", len(got), got[0])
	}
}

func TestScreen_PendOverflowDropped(t *testing.T) {
	s := NewScreen(5, 40)
	big := make([]byte, maxPend+1)
	for i := range big {
		big[i] = 'a'
	}
	_, _ = s.Write(append([]byte("\x1b]7577;"), big...))
	_, _ = s.Write([]byte("\x07ok"))
	if got := s.OSC(); len(got) != 0 {
		t.Fatalf("osc %d", len(got))
	}
	if got := s.CaptureVisible(); got != "ok" {
		t.Fatalf("grid %q", got)
	}
}
