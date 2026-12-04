package kvekto

import (
	"context"
	"math"
	"strconv"
	"strings"
	"time"
)

func (c *Commands) handleGet(_ context.Context, parts []string) (string, resultType) {
	if len(parts) != 1 {
		return "you must specify key", resultError
	}
	v, ok := c.store.getV(parts[0])
	if !ok {
		return "", resultNil
	}
	return v, resultOk
}

func (c *Commands) handleSet(_ context.Context, parts []string) (string, resultType) {
	if len(parts) < 2 || len(parts) > 6 {
		return "usage: SET key value [NX|XX] [GET] [EX s|PX ms|EXAT ts|PXAT ts|KEEPTTL]", resultError
	}
	key, value := parts[0], parts[1]
	var (
		nx        bool
		xx        bool
		ttlMode   string
		get       bool
		expiresAt time.Time
	)
	now := time.Now()
	flags := parts[2:]
	for i := 0; i < len(flags); i++ {
		flag := strings.ToUpper(flags[i])
		switch flag {
		case "NX":
			nx = true
		case "XX":
			xx = true
		case "GET":
			get = true
		case "EX", "PX", "EXAT", "PXAT", "KEEPTTL":
			if ttlMode != "" {
				return "'EX', 'PX', 'EXAT', 'PXAT', 'KEEPTTL' are mutually exclusive", resultError
			}
			ttlMode = flag
			if ttlMode != "KEEPTTL" {
				if i+1 >= len(flags) {
					return "you must specify time if you use ttl option", resultError
				}
				i++
				nStr := flags[i]
				n, err := strconv.ParseInt(nStr, 10, 64)
				if err != nil || n <= 0 {
					return "time must be a positive integer", resultError
				}
				switch ttlMode {
				case "EX":
					if n > math.MaxInt64/int64(time.Second) {
						return "invalid time", resultError
					}
					expiresAt = now.Add(time.Duration(n) * time.Second)
				case "PX":
					if n > math.MaxInt64/int64(time.Millisecond) {
						return "invalid time", resultError
					}
					expiresAt = now.Add(time.Duration(n) * time.Millisecond)
				case "EXAT":
					expiresAt = time.Unix(n, 0)
				case "PXAT":
					expiresAt = time.UnixMilli(n)
				}
			}
		default:
			return "unknown flag, available flags: [NX|XX] [GET] [EX s|PX ms|EXAT ts|PXAT ts|KEEPTTL]", resultError
		}

	}
	if nx && xx {
		return "'NX' with 'XX' are mutually exclusive", resultError
	}
	var (
		result string
		rt     = resultOk
	)
	c.store.underLock(func() {
		var forceTTL bool
		if nx || xx || ttlMode == "KEEPTTL" || get {
			v, ok := c.store.getLocked(key, now)
			if get {
				if ok {
					result = v.v
				} else {
					rt = resultNil
				}
			}
			if nx && ok {
				if !get {
					rt = resultNil
				}
				return
			}
			if xx && !ok {
				rt = resultNil
				return
			}
			if ok && ttlMode == "KEEPTTL" {
				expiresAt = v.expiresAt
				forceTTL = v.ttlOn
			}
		}
		c.store.setLocked(key, value, expiresAt, (ttlMode != "" && ttlMode != "KEEPTTL") || forceTTL)
	})
	return result, rt
}

func (c *Commands) handleDel(_ context.Context, parts []string) (string, resultType) {
	if len(parts) == 0 {
		return "you must specify at least one key", resultError
	}
	return strconv.Itoa(c.store.del(parts)), resultOk
}

func (c *Commands) handleExpire(uom time.Duration) Handler {
	return func(ctx context.Context, parts []string) (string, resultType) {
		if len(parts) < 2 || len(parts) > 4 {
			return "you must specify key and seconds, optionally 'NX' OR 'XX' and 'GT' OR 'LT'", resultError
		}
		var (
			nx bool
			xx bool
			gt bool
			lt bool
		)
		key, nStr := parts[0], parts[1]
		nInt, err := strconv.ParseInt(nStr, 10, 64)
		if err != nil {
			return "ttl must be an integer", resultError
		}
		if nInt > math.MaxInt64/int64(uom) || nInt < math.MinInt64/int64(uom) {
			return "invalid ttl", resultError
		}
		n := time.Duration(nInt) * uom
		for _, flag := range parts[2:] {
			switch strings.ToUpper(flag) {
			case "NX":
				nx = true
			case "XX":
				xx = true
			case "GT":
				gt = true
			case "LT":
				lt = true
			default:
				return "unknown flag, available flags: 'NX', 'XX', 'GT', 'LT'", resultError
			}
		}
		if nx && xx {
			return "'NX' with 'XX' are mutually exclusive", resultError
		}
		if lt && gt {
			return "'GT' with 'LT' are mutually exclusive", resultError
		}
		if nx && (gt || lt) {
			return "'NX' with 'LT' or 'GT' is mutually exclusive", resultError
		}
		now := time.Now()
		res := "0"
		c.store.underLock(func() {
			v, ok := c.store.getLocked(key, now)
			if !ok {
				return
			}
			if nx && v.ttlOn {
				return
			}
			if xx && !v.ttlOn {
				return
			}
			delta := time.Duration(math.MaxInt64)
			if v.ttlOn {
				delta = v.expiresAt.Sub(now)
			}
			if gt && n <= delta {
				return
			}
			if lt && n >= delta {
				return
			}
			res = "1"
			c.store.setLocked(key, v.v, now.Add(n), true)
		})
		return res, resultOk
	}
}

func (c *Commands) handleTtl(uom time.Duration) Handler {
	return func(_ context.Context, parts []string) (string, resultType) {
		if len(parts) != 1 {
			return "you must specify key", resultError
		}
		now := time.Now()
		v, ok := c.store.get(parts[0], now)
		if !ok {
			return "-2", resultOk
		}
		if !v.ttlOn {
			return "-1", resultOk
		}
		remaining := v.expiresAt.Sub(now)
		return strconv.FormatInt(int64(remaining/uom), 10), resultOk
	}
}

func (c *Commands) handlePersist(_ context.Context, parts []string) (string, resultType) {
	if len(parts) != 1 {
		return "you must specify key", resultError
	}
	key := parts[0]
	result := "0"
	c.store.underLock(func() {
		v, ok := c.store.getLocked(key, time.Now())
		if !ok {
			return
		}
		if !v.ttlOn {
			return
		}
		c.store.setLocked(key, v.v, time.Time{}, false)
		result = "1"
	})
	return result, resultOk
}
