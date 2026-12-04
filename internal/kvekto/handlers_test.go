package kvekto

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"
)

type step struct {
	cmd      string
	zawarudo time.Duration
	rt       resultType
	res      string
	check    func(t *testing.T, res string)
}

type cmdCase struct {
	name  string
	setup []string
	steps []step
}

func exec(ctx context.Context, c *Commands, line string) (string, resultType) {
	parts := strings.Fields(line)
	h, ok := c.lookup(strings.ToUpper(parts[0]))
	if !ok {
		return "unknown command", resultError
	}
	return h(ctx, parts[1:])
}

func runCases(t *testing.T, cases []cmdCase) {
	t.Helper()
	ctx := context.Background()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := NewCommands(NewStore())
			for _, cmd := range tc.setup {
				if res, rt := exec(ctx, c, cmd); rt == resultError {
					t.Fatalf("setup %q failed: %q", cmd, res)
				}
			}
			for i, s := range tc.steps {
				time.Sleep(s.zawarudo)
				res, rt := exec(ctx, c, s.cmd)
				if rt != s.rt {
					t.Errorf("step %d %q: got type %v (%q), want %v", i, s.cmd, rt, res, s.rt)
					continue
				}
				if s.check != nil {
					s.check(t, res)
				} else if res != s.res {
					t.Errorf("step %d %q: got %q, want %q", i, s.cmd, res, s.res)
				}
			}
		})
	}
}

func between(lo, hi int64) func(t *testing.T, res string) {
	return func(t *testing.T, res string) {
		t.Helper()
		n, err := strconv.ParseInt(res, 10, 64)
		if err != nil || n < lo || n > hi {
			t.Errorf("got %q, want integer in [%d, %d]", res, lo, hi)
		}
	}
}

const (
	errSetUsage   = "usage: SET key value [NX|XX] [GET] [EX s|PX ms|EXAT ts|PXAT ts|KEEPTTL]"
	errSetFlag    = "unknown flag, available flags: [NX|XX] [GET] [EX s|PX ms|EXAT ts|PXAT ts|KEEPTTL]"
	errTTLExcl    = "'EX', 'PX', 'EXAT', 'PXAT', 'KEEPTTL' are mutually exclusive"
	errNXXX       = "'NX' with 'XX' are mutually exclusive"
	errExpireArgs = "you must specify key and seconds, optionally 'NX' OR 'XX' and 'GT' OR 'LT'"
	errExpireFlag = "unknown flag, available flags: 'NX', 'XX', 'GT', 'LT'"
)

func TestCommands_handleGet(t *testing.T) {
	runCases(t, []cmdCase{
		{name: "no args", steps: []step{{cmd: "GET", rt: resultError, res: "you must specify key"}}},
		{name: "too many args", steps: []step{{cmd: "GET k0 k1", rt: resultError, res: "you must specify key"}}},
		{name: "existing", setup: []string{"SET k0 v0"}, steps: []step{{cmd: "GET k0", rt: resultOk, res: "v0"}}},
		{name: "missing", steps: []step{{cmd: "GET k0", rt: resultNil}}},
		{name: "expired", setup: []string{"SET k0 v0 PX 1"}, steps: []step{{cmd: "GET k0", zawarudo: 2 * time.Millisecond, rt: resultNil}}},
		{name: "lowercase command", setup: []string{"set k0 v0"}, steps: []step{{cmd: "get k0", rt: resultOk, res: "v0"}}},
	})
}

func TestCommands_handleSet(t *testing.T) {
	runCases(t, []cmdCase{
		{name: "too few args", steps: []step{{cmd: "SET k0", rt: resultError, res: errSetUsage}}},
		{name: "unknown flag", steps: []step{{cmd: "SET k0 v0 FOO", rt: resultError, res: errSetFlag}}},
		{name: "nx with xx", steps: []step{{cmd: "SET k0 v0 NX XX", rt: resultError, res: errNXXX}}},
		{name: "two ttl options", steps: []step{{cmd: "SET k0 v0 EX 10 PX 10", rt: resultError, res: errTTLExcl}}},
		{name: "ex with keepttl", steps: []step{{cmd: "SET k0 v0 KEEPTTL EX 10", rt: resultError, res: errTTLExcl}}},
		{name: "ex without number", steps: []step{{cmd: "SET k0 v0 EX", rt: resultError, res: "you must specify time if you use ttl option"}}},
		{name: "ex zero", steps: []step{{cmd: "SET k0 v0 EX 0", rt: resultError, res: "time must be a positive integer"}}},
		{name: "ex negative", steps: []step{{cmd: "SET k0 v0 EX -5", rt: resultError, res: "time must be a positive integer"}}},
		{name: "ex not a number", steps: []step{{cmd: "SET k0 v0 EX abc", rt: resultError, res: "time must be a positive integer"}}},
		{name: "ex overflow", steps: []step{{cmd: "SET k0 v0 EX 9223372036854775807", rt: resultError, res: "invalid time"}}},
		{name: "keepttl last arg", steps: []step{{cmd: "SET k0 v0 KEEPTTL", rt: resultOk}}},
		{name: "lowercase flags", steps: []step{
			{cmd: "SET k0 v0 nx px 1", rt: resultOk},
			{cmd: "GET k0", zawarudo: 2 * time.Millisecond, rt: resultNil},
		}},

		{name: "plain set", steps: []step{
			{cmd: "SET k0 v0", rt: resultOk},
			{cmd: "GET k0", rt: resultOk, res: "v0"},
		}},
		{name: "overwrite", setup: []string{"SET k0 old"}, steps: []step{
			{cmd: "SET k0 new", rt: resultOk},
			{cmd: "GET k0", rt: resultOk, res: "new"},
		}},
		{name: "plain set clears ttl", setup: []string{"SET k0 old PX 5"}, steps: []step{
			{cmd: "SET k0 new", rt: resultOk},
			{cmd: "TTL k0", rt: resultOk, res: "-1"},
			{cmd: "GET k0", zawarudo: 10 * time.Millisecond, rt: resultOk, res: "new"},
		}},

		{name: "nx on missing", steps: []step{
			{cmd: "SET k0 v0 NX", rt: resultOk},
			{cmd: "GET k0", rt: resultOk, res: "v0"},
		}},
		{name: "nx on existing", setup: []string{"SET k0 old"}, steps: []step{
			{cmd: "SET k0 new NX", rt: resultNil},
			{cmd: "GET k0", rt: resultOk, res: "old"},
		}},
		{name: "nx on expired", setup: []string{"SET k0 old PX 1"}, steps: []step{
			{cmd: "SET k0 new NX", zawarudo: 2 * time.Millisecond, rt: resultOk},
			{cmd: "GET k0", rt: resultOk, res: "new"},
		}},
		{name: "xx on missing", steps: []step{
			{cmd: "SET k0 v0 XX", rt: resultNil},
			{cmd: "GET k0", rt: resultNil},
		}},
		{name: "xx on existing", setup: []string{"SET k0 old"}, steps: []step{
			{cmd: "SET k0 new XX", rt: resultOk},
			{cmd: "GET k0", rt: resultOk, res: "new"},
		}},

		{name: "get on missing", steps: []step{
			{cmd: "SET k0 v0 GET", rt: resultNil},
			{cmd: "GET k0", rt: resultOk, res: "v0"},
		}},
		{name: "get on existing", setup: []string{"SET k0 old"}, steps: []step{
			{cmd: "SET k0 new GET", rt: resultOk, res: "old"},
			{cmd: "GET k0", rt: resultOk, res: "new"},
		}},
		{name: "nx get on existing", setup: []string{"SET k0 old"}, steps: []step{
			{cmd: "SET k0 new NX GET", rt: resultOk, res: "old"},
			{cmd: "GET k0", rt: resultOk, res: "old"},
		}},
		{name: "xx get on missing", steps: []step{
			{cmd: "SET k0 v0 XX GET", rt: resultNil},
			{cmd: "GET k0", rt: resultNil},
		}},

		{name: "ex", steps: []step{
			{cmd: "SET k0 v0 EX 100", rt: resultOk},
			{cmd: "TTL k0", rt: resultOk, check: between(99, 100)},
		}},
		{name: "px expires", steps: []step{
			{cmd: "SET k0 v0 PX 1", rt: resultOk},
			{cmd: "GET k0", zawarudo: 2 * time.Millisecond, rt: resultNil},
		}},
		{name: "exat in past", steps: []step{
			{cmd: "SET k0 v0 EXAT 1", rt: resultOk},
			{cmd: "GET k0", rt: resultNil},
		}},
		{name: "pxat in future", steps: []step{
			{cmd: "SET k0 v0 PXAT " + strconv.FormatInt(time.Now().Add(time.Hour).UnixMilli(), 10), rt: resultOk},
			{cmd: "TTL k0", rt: resultOk, check: between(3590, 3600)},
		}},
		{name: "keepttl keeps ttl", setup: []string{"SET k0 old PX 5"}, steps: []step{
			{cmd: "SET k0 new KEEPTTL", rt: resultOk},
			{cmd: "GET k0", rt: resultOk, res: "new"},
			{cmd: "GET k0", zawarudo: 10 * time.Millisecond, rt: resultNil},
		}},
		{name: "keepttl on persistent", setup: []string{"SET k0 old"}, steps: []step{
			{cmd: "SET k0 new KEEPTTL", rt: resultOk},
			{cmd: "TTL k0", rt: resultOk, res: "-1"},
		}},
		{name: "keepttl on missing", steps: []step{
			{cmd: "SET k0 v0 KEEPTTL", rt: resultOk},
			{cmd: "TTL k0", rt: resultOk, res: "-1"},
		}},
	})
}

func TestCommands_handleDel(t *testing.T) {
	runCases(t, []cmdCase{
		{name: "no args", steps: []step{{cmd: "DEL", rt: resultError, res: "you must specify at least one key"}}},
		{name: "missing", steps: []step{{cmd: "DEL k0", rt: resultOk, res: "0"}}},
		{name: "existing", setup: []string{"SET k0 v0"}, steps: []step{
			{cmd: "DEL k0", rt: resultOk, res: "1"},
			{cmd: "GET k0", rt: resultNil},
		}},
		{name: "several", setup: []string{"SET k0 v0", "SET k2 v2"}, steps: []step{
			{cmd: "DEL k0 k1 k2", rt: resultOk, res: "2"},
		}},
		{name: "expired", setup: []string{"SET k0 v0 PX 1"}, steps: []step{
			{cmd: "DEL k0", zawarudo: 2 * time.Millisecond, rt: resultOk, res: "0"},
		}},
	})
}

func TestCommands_handleExpire(t *testing.T) {
	runCases(t, []cmdCase{
		{name: "too few args", steps: []step{{cmd: "EXPIRE k0", rt: resultError, res: errExpireArgs}}},
		{name: "not a number", steps: []step{{cmd: "EXPIRE k0 abc", rt: resultError, res: "ttl must be an integer"}}},
		{name: "overflow", steps: []step{{cmd: "EXPIRE k0 9223372036854775807", rt: resultError, res: "invalid ttl"}}},
		{name: "negative overflow", steps: []step{{cmd: "EXPIRE k0 -9223372036854775807", rt: resultError, res: "invalid ttl"}}},
		{name: "unknown flag", steps: []step{{cmd: "EXPIRE k0 10 FOO", rt: resultError, res: errExpireFlag}}},
		{name: "nx with xx", steps: []step{{cmd: "EXPIRE k0 10 NX XX", rt: resultError, res: errNXXX}}},
		{name: "gt with lt", steps: []step{{cmd: "EXPIRE k0 10 GT LT", rt: resultError, res: "'GT' with 'LT' are mutually exclusive"}}},
		{name: "nx with gt", steps: []step{{cmd: "EXPIRE k0 10 NX GT", rt: resultError, res: "'NX' with 'LT' or 'GT' is mutually exclusive"}}},

		{name: "missing", steps: []step{{cmd: "EXPIRE k0 10", rt: resultOk, res: "0"}}},
		{name: "expired", setup: []string{"SET k0 v0 PX 1"}, steps: []step{
			{cmd: "EXPIRE k0 10", zawarudo: 2 * time.Millisecond, rt: resultOk, res: "0"},
		}},
		{name: "set on persistent", setup: []string{"SET k0 v0"}, steps: []step{
			{cmd: "EXPIRE k0 100", rt: resultOk, res: "1"},
			{cmd: "TTL k0", rt: resultOk, check: between(99, 100)},
		}},
		{name: "zero deletes", setup: []string{"SET k0 v0"}, steps: []step{
			{cmd: "EXPIRE k0 0", rt: resultOk, res: "1"},
			{cmd: "GET k0", rt: resultNil},
		}},
		{name: "negative deletes", setup: []string{"SET k0 v0"}, steps: []step{
			{cmd: "EXPIRE k0 -1", rt: resultOk, res: "1"},
			{cmd: "GET k0", rt: resultNil},
		}},
		{name: "pexpire", setup: []string{"SET k0 v0"}, steps: []step{
			{cmd: "PEXPIRE k0 1", rt: resultOk, res: "1"},
			{cmd: "GET k0", zawarudo: 2 * time.Millisecond, rt: resultNil},
		}},

		{name: "nx on persistent", setup: []string{"SET k0 v0"}, steps: []step{{cmd: "EXPIRE k0 10 NX", rt: resultOk, res: "1"}}},
		{name: "nx on volatile", setup: []string{"SET k0 v0 EX 100"}, steps: []step{{cmd: "EXPIRE k0 10 NX", rt: resultOk, res: "0"}}},
		{name: "xx on persistent", setup: []string{"SET k0 v0"}, steps: []step{
			{cmd: "EXPIRE k0 10 XX", rt: resultOk, res: "0"},
			{cmd: "TTL k0", rt: resultOk, res: "-1"},
		}},
		{name: "xx on volatile", setup: []string{"SET k0 v0 EX 100"}, steps: []step{{cmd: "EXPIRE k0 10 XX", rt: resultOk, res: "1"}}},

		{name: "gt on persistent", setup: []string{"SET k0 v0"}, steps: []step{
			{cmd: "EXPIRE k0 10 GT", rt: resultOk, res: "0"},
			{cmd: "TTL k0", rt: resultOk, res: "-1"},
		}},
		{name: "lt on persistent", setup: []string{"SET k0 v0"}, steps: []step{{cmd: "EXPIRE k0 10 LT", rt: resultOk, res: "1"}}},
		{name: "xx lt on persistent", setup: []string{"SET k0 v0"}, steps: []step{{cmd: "EXPIRE k0 10 XX LT", rt: resultOk, res: "0"}}},
		{name: "gt greater", setup: []string{"SET k0 v0 EX 100"}, steps: []step{{cmd: "EXPIRE k0 200 GT", rt: resultOk, res: "1"}}},
		{name: "gt smaller", setup: []string{"SET k0 v0 EX 100"}, steps: []step{{cmd: "EXPIRE k0 50 GT", rt: resultOk, res: "0"}}},
		{name: "lt smaller", setup: []string{"SET k0 v0 EX 100"}, steps: []step{{cmd: "EXPIRE k0 50 LT", rt: resultOk, res: "1"}}},
		{name: "lt greater", setup: []string{"SET k0 v0 EX 100"}, steps: []step{{cmd: "EXPIRE k0 200 LT", rt: resultOk, res: "0"}}},
	})
}

func TestCommands_handleTtl(t *testing.T) {
	runCases(t, []cmdCase{
		{name: "no args", steps: []step{{cmd: "TTL", rt: resultError, res: "you must specify key"}}},
		{name: "missing", steps: []step{{cmd: "TTL k0", rt: resultOk, res: "-2"}}},
		{name: "persistent", setup: []string{"SET k0 v0"}, steps: []step{{cmd: "TTL k0", rt: resultOk, res: "-1"}}},
		{name: "expired", setup: []string{"SET k0 v0 PX 1"}, steps: []step{
			{cmd: "TTL k0", zawarudo: 2 * time.Millisecond, rt: resultOk, res: "-2"},
		}},
		{name: "seconds", setup: []string{"SET k0 v0 EX 100"}, steps: []step{
			{cmd: "TTL k0", rt: resultOk, check: between(99, 100)},
		}},
		{name: "milliseconds", setup: []string{"SET k0 v0 EX 100"}, steps: []step{
			{cmd: "PTTL k0", rt: resultOk, check: between(99000, 100000)},
		}},
	})
}

func TestCommands_handlePersist(t *testing.T) {
	runCases(t, []cmdCase{
		{name: "no args", steps: []step{{cmd: "PERSIST", rt: resultError, res: "you must specify key"}}},
		{name: "missing", steps: []step{{cmd: "PERSIST k0", rt: resultOk, res: "0"}}},
		{name: "persistent", setup: []string{"SET k0 v0"}, steps: []step{{cmd: "PERSIST k0", rt: resultOk, res: "0"}}},
		{name: "volatile", setup: []string{"SET k0 v0 PX 5"}, steps: []step{
			{cmd: "PERSIST k0", rt: resultOk, res: "1"},
			{cmd: "TTL k0", rt: resultOk, res: "-1"},
			{cmd: "GET k0", zawarudo: 10 * time.Millisecond, rt: resultOk, res: "v0"},
		}},
	})
}
