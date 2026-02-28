package errs

import (
	"errors"
	"net/http"

	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

func IsCode(err error, code string) bool {
	for err != nil {
		var ae *AppError
		if errors.As(err, &ae) && ae.Code == code {
			return true
		}
		err = errors.Unwrap(err)
	}
	return false
}

func (e *AppError) HTTPStatus() int {
	switch e.Code {
	case CodeBadRequest, CodeValidationError:
		return http.StatusBadRequest
	case CodeUnauthorized, CodeInvalidCredentials, CodeTokenExpired, CodeTokenInvalid:
		return http.StatusUnauthorized
	case CodeForbidden, CodeAccountDisabled, CodeAccountLocked, CodePermissionDenied:
		return http.StatusForbidden
	case CodeNotFound, CodeRecordNotFound:
		return http.StatusNotFound
	case CodeRecordAlreadyExists:
		return http.StatusConflict
	case CodeResourceLocked:
		return http.StatusLocked
	default:
		return http.StatusInternalServerError
	}
}

func GrpcError(err error) error {
	if err == nil {
		return nil
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		return grpcstatus.Error(mapAppCodeToGRPC(appErr.Code), appErr.Message)
	}
	return grpcstatus.Error(codes.Internal, err.Error())
}

func mapAppCodeToGRPC(code string) codes.Code {
	switch code {
	case CodeBadRequest, CodeValidationError:
		return codes.InvalidArgument
	case CodeUnauthorized, CodeInvalidCredentials, CodeTokenExpired, CodeTokenInvalid, CodeAuthenticationFailed:
		return codes.Unauthenticated
	case CodeForbidden, CodeAccountDisabled, CodeAccountLocked, CodePermissionDenied:
		return codes.PermissionDenied
	case CodeNotFound, CodeRecordNotFound:
		return codes.NotFound
	case CodeDatabaseError:
		return codes.Internal
	case CodeRecordAlreadyExists:
		return codes.AlreadyExists
	case CodeResourceLocked:
		return codes.FailedPrecondition
	default:
		return codes.Internal
	}
}
