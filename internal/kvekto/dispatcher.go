package kvekto

import (
	"context"
	"strings"
)

type resultType int

const (
	resultError resultType = iota
	resultOk
	resultNil
)

var resultTypeToString = [...]string{
	resultError: "ERR",
	resultOk:    "OK",
	resultNil:   "NIL",
}

func (rt resultType) String() string {
	return resultTypeToString[rt]
}

func format(rt resultType, message string) string {
	if message == "" {
		return rt.String()
	}
	return rt.String() + " " + message
}

func (s Server) dispatch(ctx context.Context, frame string) string {
	parts := strings.Fields(frame)
	if len(parts) == 0 {
		return format(resultError, "no command")
	}
	handler, ok := s.cmds.lookup(strings.ToUpper(parts[0]))
	if !ok {
		return format(resultError, "unknown command")
	}
	result, rt := handler(ctx, parts[1:])
	return format(rt, result)
}
