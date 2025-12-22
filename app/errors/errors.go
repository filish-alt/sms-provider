package errors

import (
	"net/http"

	"github.com/joomcode/errorx"
)

var (
	NSDatabase     = errorx.NewNamespace("database")
	NSValidation   = errorx.NewNamespace("validation")
	NSNotFound     = errorx.NewNamespace("not_found")
	NSServer       = errorx.NewNamespace("server")
	NSHTTP         = errorx.NewNamespace("http")
	NSBadRequest   = errorx.NewNamespace("bad_request")
	NSUnauthorized = errorx.NewNamespace("unauthorized")
	NSAuthClient   = errorx.NewNamespace("authorization_client")
	NSAlreadyExist = errorx.NewNamespace("already_exist")
)

var (
	AccessDenied = errorx.RegisterTrait("access_denied")
	Ineligible   = errorx.RegisterTrait("ineligible")
)

var (
	ErrAuthClient               = errorx.NewType(NSAuthClient, "authorization_client_error")
	ErrAcessError               = errorx.NewType(NSUnauthorized, "unauthorized", AccessDenied)
	ErrInvalidUserInput         = errorx.NewType(NSValidation, "invalid_user_input")
	ErrUnableToGet              = errorx.NewType(NSDatabase, "unable_to_get")
	ErrInternalServerError      = errorx.NewType(NSServer, "internal_server_error")
	ErrUnableToUpdate           = errorx.NewType(NSDatabase, "unable_to_update")
	ErrUnableToCreate           = errorx.NewType(NSDatabase, "unable_to_create")
	ErrDBDelError               = errorx.NewType(NSDatabase, "delete_error")
	ErrNoRecordFound            = errorx.NewType(NSNotFound, "no_record_found")
	ErrHTTPRequestPrepareFailed = errorx.NewType(NSHTTP, "http_request_prepare_failed")
	ErrBadRequest               = errorx.NewType(NSBadRequest, "bad_request")
	ErrAlreadyExist             = errorx.NewType(NSAlreadyExist, "already_exist")
)

var ErrorMap = map[*errorx.Type]int{
	ErrAuthClient:               http.StatusBadRequest,
	ErrAcessError:               http.StatusUnauthorized,
	ErrInvalidUserInput:         http.StatusBadRequest,
	ErrUnableToGet:              http.StatusNotFound,
	ErrInternalServerError:      http.StatusInternalServerError,
	ErrUnableToUpdate:           http.StatusInternalServerError,
	ErrUnableToCreate:           http.StatusInternalServerError,
	ErrDBDelError:               http.StatusInternalServerError,
	ErrNoRecordFound:            http.StatusNotFound,
	ErrHTTPRequestPrepareFailed: http.StatusInternalServerError,
	ErrBadRequest:               http.StatusBadRequest,
	ErrAlreadyExist:             http.StatusConflict,
}
