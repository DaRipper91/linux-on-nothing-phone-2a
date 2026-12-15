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
	ok := Watch(context.Background(), time.Minute, func(string, int) bool { return false }, nil,
		func(st WatchStatus) { states = append(states, st.State) },
		func(time.Duration) {}, now)
	if ok || len(states) == 0 || states[len(states)-1] != "timeout" {
		t.Fatalf("expected timeout, ok=%v states=%v", ok, states)
	}

	// Immediate SSH + working key login path
	ok = Watch(context.Background(), time.Minute, func(_ string, p int) bool { return p == 22 },
		func() bool { return true }, nil, func(time.Duration) {}, func() time.Time { return base })
	if !ok {
		t.Fatal("expected watch to succeed when SSH and key login work")
	}

	// SSH port open before key login is ready (PR #21 parity: False, False, True)
	attempts := []bool{false, false, true}
	idx := 0
	var seen []WatchStatus
	ok = Watch(context.Background(), time.Minute, func(_ string, p int) bool { return p == 22 },
		func() bool {
			v := attempts[idx]
			idx++
			return v
		},
		func(st WatchStatus) { seen = append(seen, st) },
		func(time.Duration) {},
		func() time.Time { return base },
	)
	if !ok || idx != 3 {
		t.Fatalf("expected watch to wait for 3rd login attempt, ok=%v idx=%d", ok, idx)
	}
	if len(seen) != 3 || seen[0].State != "ssh_wait" || !seen[0].StateChanged || seen[1].StateChanged || seen[2].State != "ssh" {
		t.Fatalf("unexpected watch status progression: %+v", seen)
	}
}
