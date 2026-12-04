package kvekto

import (
	"context"
	"math"
	"strconv"
	"strings"
	"time"
)

func (s *Store) handleGet(_ context.Context, parts []string) (string, resultType) {
	if len(parts) != 1 {
		return "you must specify key", resultError
	}
	v, ok := s.getV(parts[0])
	if !ok {
		return "", resultNil
	}
	return v, resultOk
}

func (s *Store) handleSet(_ context.Context, parts []string) (string, resultType) {
	if len(parts) != 2 && len(parts) != 4 {
		return "you must specify key and value, optionally ttl", resultError
	}
	var (
		key   string
		value string
		ttl   time.Duration
	)
	key, value = parts[0], parts[1]
	if len(parts) == 4 {
		ex, nStr := parts[2], parts[3]
		var uom time.Duration
		switch strings.ToUpper(ex) {
		case "EX":
			uom = time.Second
		case "PX":
			uom = time.Millisecond
		default:
			return "ttl uom flag must be 'EX' or 'PX'", resultError
		}
		n, err := strconv.ParseInt(nStr, 10, 64)
		if err != nil || n <= 0 {
			return "ttl must be a positive integer", resultError
		}
		if n > math.MaxInt64/int64(uom) {
			return "invalid ttl", resultError
		}
		ttl = uom * time.Duration(n)
	}
	s.set(key, value, time.Now().Add(ttl), ttl != 0)
	return "", resultOk
}

func (s *Store) handleDel(_ context.Context, parts []string) (string, resultType) {
	if len(parts) == 0 {
		return "you must specify at least one key", resultError
	}
	return strconv.Itoa(s.del(parts)), resultOk
}

func (s *Store) handleExpire(uom time.Duration) Handler {
	return func(ctx context.Context, parts []string) (string, resultType) {
		if len(parts) < 2 || len(parts) > 4 {
			return "you must specify key and seconds, optionally 'NX' OR 'XX' and 'GT' OR 'LT'", resultError
		}
		var (
			key string
			n   time.Duration
			nx  bool
			xx  bool
			gt  bool
			lt  bool
		)
		key, nStr := parts[0], parts[1]
		nInt, err := strconv.ParseInt(nStr, 10, 64)
		if err != nil {
			return "ttl must be an integer", resultError
		}
		if nInt > math.MaxInt64/int64(uom) || nInt < math.MinInt64/int64(uom) {
			return "invalid ttl", resultError
		}
		n = time.Duration(nInt) * uom
		flags := parts[2:]
		for _, flag := range flags {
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
			return "you can not use 'NX' and 'XX' at the same time", resultError
		}
		if lt && gt {
			return "you can not use 'GT' and 'LT' at the same time", resultError
		}
		if nx && (gt || lt) {
			return "you can not use 'NX' AND 'LT'/'GT'", resultError
		}
		now := time.Now()
		res := "0"
		s.underLock(func() {
			v, ok := s.getLocked(key, now)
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
			s.setLocked(key, v.v, now.Add(n), true)
		})
		return res, resultOk
	}
}

func (s *Store) handleTtl(uom time.Duration) Handler {
	return func(_ context.Context, parts []string) (string, resultType) {
		if len(parts) != 1 {
			return "you must specify key", resultError
		}
		now := time.Now()
		v, ok := s.get(parts[0], now)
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

func (s *Store) handlePersist(_ context.Context, parts []string) (string, resultType) {
	if len(parts) != 1 {
		return "you must specify key", resultError
	}
	key := parts[0]
	result := "0"
	s.underLock(func() {
		v, ok := s.getLocked(key, time.Now())
		if !ok {
			return
		}
		if !v.ttlOn {
			return
		}
		s.setLocked(key, v.v, time.Time{}, false)
		result = "1"
	})
	return result, resultOk
}
