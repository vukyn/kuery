package http

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"reflect"
	"testing"

	pkgErr "github.com/vukyn/kuery/http/errors"

	"github.com/gofiber/fiber/v2"
)

func respond(t *testing.T, err error) (int, map[string]any) {
	t.Helper()
	app := fiber.New()
	app.Get("/boom", func(c *fiber.Ctx) error { return Err(c, err) })

	res, testErr := app.Test(httptest.NewRequest("GET", "/boom", nil))
	if testErr != nil {
		t.Fatalf("request: %v", testErr)
	}
	defer res.Body.Close()

	raw, _ := io.ReadAll(res.Body)
	body := map[string]any{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &body)
	}
	return res.StatusCode, body
}

func TestErrCarriesTheStableCode(t *testing.T) {
	status, body := respond(t, pkgErr.WithCode(pkgErr.NotFound("place not found"), "PLACE_NOT_FOUND"))

	if status != fiber.StatusNotFound {
		t.Fatalf("status = %d", status)
	}
	if body["error_code"] != "PLACE_NOT_FOUND" {
		t.Errorf("error_code = %v", body["error_code"])
	}
	if body["message"] != "place not found" {
		t.Errorf("message = %v, want it unchanged alongside the code", body["message"])
	}
}

// ⚠️ omitempty is what makes this addition safe for every service already on
// the envelope: an error with no code produces byte-identical JSON to before.
func TestAnUncodedErrorAddsNoField(t *testing.T) {
	_, body := respond(t, pkgErr.InvalidRequest("email is not valid"))

	if _, present := body["error_code"]; present {
		t.Errorf("error_code must be absent, not empty: %v", body)
	}
}

// ⚠️ A code on a 5xx would name the subsystem that failed — precisely the
// internal detail the generic 5xx body exists to withhold. The message is
// already replaced; the code must not reintroduce the leak.
func TestA5xxLeaksNeitherMessageNorCode(t *testing.T) {
	_, body := respond(t, pkgErr.WithCode(pkgErr.DatabaseError(`pq: relation "moments" does not exist`), "DATABASE_ERROR"))

	if body["message"] != "internal server error" {
		t.Errorf("message = %v, want the generic body", body["message"])
	}
	if _, present := body["error_code"]; present {
		t.Errorf("a 5xx must carry no error_code, got %v", body["error_code"])
	}
}

func TestAValidationCodeReachesTheResponse(t *testing.T) {
	status, body := respond(t, pkgErr.AsInvalidRequest(pkgErr.Validation("EMAIL_REQUIRED", "email is required")))

	if status != fiber.StatusBadRequest {
		t.Fatalf("status = %d", status)
	}
	if body["error_code"] != "EMAIL_REQUIRED" {
		t.Errorf("error_code = %v", body["error_code"])
	}
}

func TestADefaultCodeReachesTheResponse(t *testing.T) {
	_, body := respond(t, pkgErr.WithDefaultCode(pkgErr.NotFound("place not found"), "NOT_FOUND"))

	if body["error_code"] != "NOT_FOUND" {
		t.Errorf("error_code = %v", body["error_code"])
	}
}

// A default code applied at a boundary must not reintroduce what the generic
// 5xx body withholds.
func TestADefaultCodeOnA5xxStaysAbsent(t *testing.T) {
	_, body := respond(t, pkgErr.WithDefaultCode(pkgErr.InternalServerError("disk full"), "INTERNAL"))

	if _, present := body["error_code"]; present {
		t.Errorf("a 5xx must carry no error_code, got %v", body["error_code"])
	}
}

// respondWith runs one handler and returns the status and the decoded body.
func respondWith(t *testing.T, handler fiber.Handler) (int, map[string]any) {
	t.Helper()
	app := fiber.New()
	app.Get("/auth", handler)

	res, testErr := app.Test(httptest.NewRequest("GET", "/auth", nil))
	if testErr != nil {
		t.Fatalf("request: %v", testErr)
	}
	defer res.Body.Close()

	raw, _ := io.ReadAll(res.Body)
	body := map[string]any{}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("decode %q: %v", raw, err)
	}
	return res.StatusCode, body
}

// ⚠️ The 401 bodies and the bare 403 body must carry NO `message` key: clients
// fall back to their own wording when it is absent, and a message would
// replace that wording with server prose. Exact-body comparison catches an
// added key as well as a changed one.
func TestAuthStatusesAnswerTheirExactBody(t *testing.T) {
	cases := []struct {
		name    string
		handler fiber.Handler
		status  int
		body    map[string]any
	}{
		{
			name:    "bare Unauthorized",
			handler: func(c *fiber.Ctx) error { return Unauthorized(c) },
			status:  fiber.StatusUnauthorized,
			body:    map[string]any{"error": "Unauthorized", "code": float64(401), "error_code": "UNAUTHORIZED"},
		},
		{
			name:    "bare Forbidden",
			handler: func(c *fiber.Ctx) error { return Forbidden(c) },
			status:  fiber.StatusForbidden,
			body:    map[string]any{"error": "Forbidden", "code": float64(403), "error_code": "FORBIDDEN"},
		},
		{
			name:    "Err 401 without a code",
			handler: func(c *fiber.Ctx) error { return Err(c, pkgErr.Unauthorized("token is invalid")) },
			status:  fiber.StatusUnauthorized,
			body:    map[string]any{"error": "Unauthorized", "code": float64(401), "error_code": "UNAUTHORIZED"},
		},
		{
			name: "Err 401 with its own code",
			handler: func(c *fiber.Ctx) error {
				return Err(c, pkgErr.WithCode(pkgErr.Unauthorized("token expired"), "TOKEN_EXPIRED"))
			},
			status: fiber.StatusUnauthorized,
			body:   map[string]any{"error": "Unauthorized", "code": float64(401), "error_code": "TOKEN_EXPIRED"},
		},
		{
			name:    "Err 403 without a code keeps its message",
			handler: func(c *fiber.Ctx) error { return Err(c, pkgErr.Forbidden("not your garden")) },
			status:  fiber.StatusForbidden,
			body:    map[string]any{"error": "Forbidden", "code": float64(403), "message": "not your garden", "error_code": "FORBIDDEN"},
		},
		{
			name: "Err 403 with its own code",
			handler: func(c *fiber.Ctx) error {
				return Err(c, pkgErr.WithCode(pkgErr.Forbidden("owner only"), "OWNER_ONLY"))
			},
			status: fiber.StatusForbidden,
			body:   map[string]any{"error": "Forbidden", "code": float64(403), "message": "owner only", "error_code": "OWNER_ONLY"},
		},
		{
			name: "Err 403 keeps its details",
			handler: func(c *fiber.Ctx) error {
				return Err(c, pkgErr.WithDetails(pkgErr.Forbidden("locked"), map[string]any{"id": "x"}))
			},
			status: fiber.StatusForbidden,
			body:   map[string]any{"error": "Forbidden", "code": float64(403), "message": "locked", "error_code": "FORBIDDEN", "data": map[string]any{"id": "x"}},
		},
		// Regression: every other status keeps the envelope it had, with no
		// `error` key.
		{
			name:    "Err 400 has no error key",
			handler: func(c *fiber.Ctx) error { return Err(c, pkgErr.InvalidRequest("email is not valid")) },
			status:  fiber.StatusBadRequest,
			body:    map[string]any{"code": float64(400), "message": "email is not valid"},
		},
		{
			name: "Err 404 with a code has no error key",
			handler: func(c *fiber.Ctx) error {
				return Err(c, pkgErr.WithCode(pkgErr.NotFound("place not found"), "PLACE_NOT_FOUND"))
			},
			status: fiber.StatusNotFound,
			body:   map[string]any{"code": float64(404), "message": "place not found", "error_code": "PLACE_NOT_FOUND"},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			status, body := respondWith(t, testCase.handler)
			if status != testCase.status {
				t.Fatalf("status = %d, want %d", status, testCase.status)
			}
			if !reflect.DeepEqual(body, testCase.body) {
				t.Errorf("body = %v\n want %v", body, testCase.body)
			}
		})
	}
}
