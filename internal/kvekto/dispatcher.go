package kvekto

import (
	"context"
	"strings"
)

type resultType int

const (
	resultError resultType = iota
	resultOk
)

var resultTypeToString = [...]string{
	resultError: "ERR",
	resultOk:    "OK",
}

func (rt resultType) String() string {
	return resultTypeToString[rt]
}

func format(rt resultType, message string) string {
	return rt.String() + " " + message
}

func (s Server) dispatch(ctx context.Context, frame string) string {
	parts := strings.Fields(frame)
	if len(parts) == 0 {
		return format(resultError, "no command")
	}
	handler, ok := s.handlers[parts[0]]
	if !ok {
		return format(resultError, "unknown command")
	}
	result, ok := handler(ctx, parts[1:])
	if !ok {
		return format(resultError, result)
	}
	return format(resultOk, result)
}
