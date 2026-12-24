package apierrors_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/apierrors"
	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
	tagmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/tags"
)

func TestClassifyMapsDomainErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		err    error
		code   string
		status int
		msg    string
	}{
		"unauthenticated":            {err: apierrors.ErrUnauthenticated, code: "UNAUTHENTICATED", status: http.StatusUnauthorized, msg: "authentication failed"},
		"unimplemented":              {err: apierrors.ErrUnimplemented, code: "UNIMPLEMENTED", status: http.StatusNotImplemented, msg: "not implemented"},
		"invalid argument":           {err: apierrors.ErrInvalidArgument, code: "INVALID_ARGUMENT", status: http.StatusBadRequest, msg: "invalid argument"},
		"deadline":                   {err: context.DeadlineExceeded, code: "DEADLINE_EXCEEDED", status: http.StatusGatewayTimeout, msg: "request deadline exceeded"},
		"forbidden":                  {err: models.ErrForbidden, code: "FORBIDDEN", status: http.StatusForbidden, msg: "forbidden"},
		"not found":                  {err: models.ErrNotFound, code: "NOT_FOUND", status: http.StatusNotFound, msg: "not found"},
		"invalid cursor":             {err: models.ErrInvalidCursor, code: "INVALID_ARGUMENT", status: http.StatusBadRequest, msg: "invalid cursor"},
		"conflict":                   {err: models.ErrConflict, code: "FAILED_PRECONDITION", status: http.StatusPreconditionFailed, msg: "conflicting message"},
		"unavailable":                {err: models.ErrUnavailable, code: "UNAVAILABLE", status: http.StatusServiceUnavailable, msg: "service unavailable"},
		"unavailable wraps deadline": {err: errors.Join(models.ErrUnavailable, context.DeadlineExceeded), code: "UNAVAILABLE", status: http.StatusServiceUnavailable, msg: "service unavailable"},
		"validation":                 {err: &chatmodels.ValidationError{Field: "title", Reason: "must not be empty"}, code: "INVALID_ARGUMENT", status: http.StatusBadRequest, msg: "title must not be empty"},
		"post validation":            {err: &postmodels.ValidationError{Field: "body", Reason: "must not be empty"}, code: "INVALID_ARGUMENT", status: http.StatusBadRequest, msg: "body must not be empty"},
		"tag validation":             {err: &tagmodels.ValidationError{Field: "name", Reason: "must not be empty"}, code: "INVALID_ARGUMENT", status: http.StatusBadRequest, msg: "name must not be empty"},
		"wrapped not found":          {err: errors.Join(models.ErrNotFound), code: "NOT_FOUND", status: http.StatusNotFound, msg: "not found"},
		"unknown":                    {err: errors.New("something broke"), code: "INTERNAL", status: http.StatusInternalServerError, msg: "internal error"},
	} {
		t.Run(name, func(t *testing.T) {
			info := apierrors.Classify(tc.err)
			if info.Code != tc.code || info.HTTPStatus != tc.status || info.Message != tc.msg {
				t.Errorf("Classify(%v) = %+v, want %s/%d/%q", tc.err, info, tc.code, tc.status, tc.msg)
			}
		})
	}
}

func TestWriteRESTAnswersWithTheClassifiedStatusAndCode(t *testing.T) {
	recorder := httptest.NewRecorder()
	apierrors.WriteREST(recorder, models.ErrNotFound)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
	var body struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Code != "NOT_FOUND" || body.Message != "not found" {
		t.Errorf("body = %+v, want the classified refusal", body)
	}
}
