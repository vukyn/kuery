package http

import (
	"net/http"

	pkgBase "github.com/vukyn/kuery/http/base"
	pkgErr "github.com/vukyn/kuery/http/errors"
	pkgLog "github.com/vukyn/kuery/log"

	"github.com/gofiber/fiber/v2"
)

func OK(c *fiber.Ctx, data any) error {
	return c.Status(fiber.StatusOK).JSON(pkgBase.Response{
		Code:    fiber.StatusOK,
		Message: "OK",
		Data:    data,
	})
}

func Err(c *fiber.Ctx, err error) error {
	switch err := err.(type) {
	case pkgErr.Error:
		switch {
		case err.Status() == http.StatusUnauthorized:
			// The bare auth shape, never the error's message: a 401 answers
			// the same body whoever wrote it. Only the code may differ.
			return writeAuth(c, http.StatusUnauthorized, "Unauthorized", codeOr(err, pkgErr.CodeUnauthorized))
		case err.Status() >= http.StatusInternalServerError:
			// 5xx carries internal detail (DB driver errors, stack/parse details).
			// Log the real message server-side but return a generic body so
			// internals never leak to the client.
			pkgLog.New().WithPkg("http").Errorf("%d %s %s: %v", err.Status(), c.Method(), c.OriginalURL(), err.Error())
			return c.Status(err.Status()).JSON(pkgBase.Response{
				Code:    err.Status(),
				Message: "internal server error",
			})
		default:
			// The stable code travels with the message on every non-5xx
			// response. A client branches on the code and translates it; the
			// message stays prose for a developer, free to be reworded.
			//
			// ⚠️ Deliberately NOT set on the 5xx branch above: a code there
			// would name the subsystem that failed, which is the internal
			// detail that branch exists to withhold.
			code := codeOr(err, "")
			// A 403 keeps its message and details, and also carries the
			// `error` word and a default code, so a client that reads only
			// those keys sees the same thing as on the bare Forbidden body.
			errorWord := ""
			if err.Status() == http.StatusForbidden {
				errorWord = "Forbidden"
				code = codeOr(err, pkgErr.CodeForbidden)
			}
			// Structured details ride in the same data field OK uses.
			var details any
			if detailed, ok := any(err).(pkgErr.Detailed); ok {
				details = detailed.Details()
			}
			return c.Status(err.Status()).JSON(pkgBase.Response{
				Code:      err.Status(),
				Message:   err.Error(),
				ErrorCode: code,
				Error:     errorWord,
				Data:      details,
			})
		}
	default:
		// Unexpected/internal error: log the real detail server-side (visible in
		// the service logs) but return a generic message so internals — parse
		// errors, stack details, secrets — never leak to the client.
		pkgLog.New().WithPkg("http").Errorf("500 %s %s: %v", c.Method(), c.OriginalURL(), err)
		return c.Status(http.StatusInternalServerError).JSON(pkgBase.Response{
			Code:    http.StatusInternalServerError,
			Message: "internal server error",
		})
	}
}

func Unauthorized(c *fiber.Ctx) error {
	return writeAuth(c, http.StatusUnauthorized, "Unauthorized", pkgErr.CodeUnauthorized)
}

func Forbidden(c *fiber.Ctx) error {
	return writeAuth(c, http.StatusForbidden, "Forbidden", pkgErr.CodeForbidden)
}

// writeAuth answers the bare auth body. It carries no message, so a client
// keeps its own wording for these statuses.
func writeAuth(c *fiber.Ctx, status int, word, code string) error {
	return c.Status(status).JSON(pkgBase.AuthResponse{
		Error:     word,
		Code:      status,
		ErrorCode: code,
	})
}

// codeOr returns the error's own stable code, or fallback when it has none.
func codeOr(err error, fallback string) string {
	if coded, ok := err.(pkgErr.Coded); ok && coded.Code() != "" {
		return coded.Code()
	}
	return fallback
}
