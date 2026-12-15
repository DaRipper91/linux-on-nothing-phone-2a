package firstboot

import (
	"context"
	"testing"
	"time"
)

func TestScrubAndWatch(t *testing.T) {
	dirty := "aa:bb:cc:dd:ee:ff 356938035643809 serialno=ABC123 192.168.1.20 10.15.19.82"
	want := "<mac> <number> serialno=<serial> <ip> 10.15.19.82"
	if got := Scrub(dirty); got != want {
		t.Fatalf("Scrub:\n got:  %q\n want: %q", got, want)
	}

	// Timeout path
	base := time.Unix(1000, 0)
	tick := 0
	now := func() time.Time {
		t := base.Add(time.Duration(tick) * 30 * time.Second)
		tick++
		return t
	}
	var states []string
	ok := Watch(context.Background(), time.Minute, func(string, int) bool { return false },
		func(st WatchStatus) { states = append(states, st.State) },
		func(time.Duration) {}, now)
	if ok || len(states) == 0 || states[len(states)-1] != "timeout" {
		t.Fatalf("expected timeout, ok=%v states=%v", ok, states)
	}

	// Immediate SSH answer path
	ok = Watch(context.Background(), time.Minute, func(_ string, p int) bool { return p == 22 },
		nil, func(time.Duration) {}, func() time.Time { return base })
	if !ok {
		t.Fatal("expected watch to succeed when SSH answers")
	}
}
