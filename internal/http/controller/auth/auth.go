package auth

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"ms-auth/internal/http/request"
	"ms-auth/internal/http/response"
	"ms-auth/internal/http/validation"
	"ms-auth/internal/http/writeJSON"
	"ms-auth/internal/model"
	"ms-auth/internal/service/auth"
	"net/http"
)

type AuthService interface {
	CreateUser(ctx context.Context, username, email, password string) error
	GetTokensByUsernameOrEmail(ctx context.Context, username, email, password string) (string, string, error)
	GetTokensByAccessToken(ctx context.Context, accessToken string) (string, string, error)
	ParseAccessToken(ctx context.Context, secret, accessToken string) (*model.AccessToken, error)
}

type Auth struct {
	AuthService AuthService
	log         *slog.Logger
}

func NewAuthControllers(service AuthService, log *slog.Logger) *Auth {
	return &Auth{
		AuthService: service,
		log:         log,
	}
}

// SignUp /api/auth/signup
func (a *Auth) SignUp(w http.ResponseWriter, r *http.Request) {
	var req request.SignUpRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		a.log.ErrorContext(r.Context(), "controller/auth.go/SignUp, error decode main request", "error", err)

		if err = writeJSON.WriteDataJSON(w, http.StatusBadRequest, response.NewErrorResponse("unknown error", response.ErrorUnknown)); err != nil {
			a.log.ErrorContext(r.Context(), "controller/auth.go/SignUp, error writing error-response when decode main request", "error", err)
		}
		return
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		a.log.ErrorContext(r.Context(), "controller/auth.go/SignUp, error decode extra request", "error", err)

		if err = writeJSON.WriteDataJSON(w, http.StatusBadRequest, response.NewErrorResponse("incorrect data", response.ErrorIncorrectDataWhenAttemptingToDecode)); err != nil {
			a.log.ErrorContext(r.Context(), "controller/auth.go/SignUp, error writing error-response when decode extra request", "error", err)
		}
		return
	}

	if errValid := validation.ValidationSignupRequest(&req); errValid != nil {
		a.log.ErrorContext(r.Context(), "controller/auth.go/SignUp, error validation main request", "error", errValid)

		if err := writeJSON.WriteDataJSON(w, http.StatusUnprocessableEntity, response.NewErrorResponse(errValid.Error(), response.ErrorValidation)); err != nil {
			a.log.ErrorContext(r.Context(), "controller/auth.go/SignUp, error writing error-response when attempting validation main request", "error", err)
		}
		return
	}

	if err := a.AuthService.CreateUser(r.Context(), req.Username, req.Email, req.Password); err != nil {

		if errors.Is(err, auth.ErrorEmailAlreadyExist) {
			if err = writeJSON.WriteDataJSON(w, http.StatusConflict, response.NewErrorResponse(err.Error(), response.ErrorEmailAlreadyExist)); err != nil {
				a.log.ErrorContext(r.Context(), "controller/auth.go/SignUp, error writing error-response when attempting create user with already exists email", "error", err)
			}
			return
		}
		if errors.Is(err, auth.ErrorUsernameAlreadyExist) {
			if err = writeJSON.WriteDataJSON(w, http.StatusConflict, response.NewErrorResponse(err.Error(), response.ErrorUsernameAlreadyExist)); err != nil {
				a.log.ErrorContext(r.Context(), "controller/auth.go/SignUp, error writing error-response when attempting create user with already exists username", "error", err)
			}
			return
		}
		a.log.ErrorContext(r.Context(), "controller/auth.go/SignUp, failed to create user in database", "error", err)
		if err = writeJSON.WriteDataJSON(w, http.StatusInternalServerError, response.NewErrorResponse("unknown error", response.ErrorUnknown)); err != nil {
			a.log.ErrorContext(r.Context(), "controller/auth.go/SignUp, error writing error-response when attempting create user", "error", err)
		}
		return
	}

	if err := writeJSON.WriteDataJSON(w, http.StatusCreated, response.NewOkResponse("registration was successful. Please wait for approval.")); err != nil {
		a.log.ErrorContext(r.Context(), "controller/auth.go/SignUp, error writing success-response when write OK response", "error", err)
	}
	return
}

// Login /api/auth/login
func (a *Auth) Login(w http.ResponseWriter, r *http.Request) {
	var req request.LoginRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		a.log.ErrorContext(r.Context(), "controller/auth.go/Login, error decode main request", "error", err)

		if err = writeJSON.WriteDataJSON(w, http.StatusBadRequest, response.NewErrorResponse("unknown error", response.ErrorUnknown)); err != nil {
			a.log.ErrorContext(r.Context(), "controller/auth.go/Login, error writing error-response when decode main request", "error", err)
		}
		return
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		a.log.ErrorContext(r.Context(), "controller/auth.go/Login, error decode extra request", "error", err)

		if err = writeJSON.WriteDataJSON(w, http.StatusBadRequest, response.NewErrorResponse("incorrect data", response.ErrorIncorrectDataWhenAttemptingToDecode)); err != nil {
			a.log.ErrorContext(r.Context(), "controller/auth.go/Login, error writing error-response when decode extra request", "error", err)
		}
		return
	}

	if errValid := validation.ValidationLoginRequest(&req); errValid != nil {
		a.log.ErrorContext(r.Context(), "controller/auth.go/Login, error validation main request", "error", errValid)

		if err := writeJSON.WriteDataJSON(w, http.StatusUnprocessableEntity, response.NewErrorResponse(errValid.Error(), response.ErrorValidation)); err != nil {
			a.log.ErrorContext(r.Context(), "controller/auth.go/Login, error writing error-response when attempting validation main request", "error", err)
		}
		return
	}

	accessToken, refreshToken, err := a.AuthService.GetTokensByUsernameOrEmail(r.Context(), req.Username, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, auth.ErrorUserNotFound) {
			if err = writeJSON.WriteDataJSON(w, http.StatusNotFound, response.NewErrorResponse(err.Error(), response.ErrorUserNotFound)); err != nil {
				a.log.ErrorContext(r.Context(), "controller/auth.go/Login, error writing error-response when attempting login user, user not found", "error", err)
			}
			return
		}
		a.log.ErrorContext(r.Context(), "controller/auth.go/Login, failed to login user in database", "error", err)
		if err = writeJSON.WriteDataJSON(w, http.StatusInternalServerError, response.NewErrorResponse("unknown error", response.ErrorUnknown)); err != nil {
			a.log.ErrorContext(r.Context(), "controller/auth.go/Login, error writing error-response when attempting login user", "error", err)
		}
		return
	}
	if err := writeJSON.WriteDataJSON(w, http.StatusOK, response.NewOkResponse(&response.TokensResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})); err != nil {
		a.log.ErrorContext(r.Context(), "controller/auth.go/Login, error writing success-response when write OK response", "error", err)
	}
	return
}

func (a *Auth) Refresh(w http.ResponseWriter, r *http.Request) {
	var req request.RefreshRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		a.log.ErrorContext(r.Context(), "controller/auth.go/Refresh, error decode main request", "error", err)

		if err = writeJSON.WriteDataJSON(w, http.StatusBadRequest, response.NewErrorResponse("unknown error", response.ErrorUnknown)); err != nil {
			a.log.ErrorContext(r.Context(), "controller/auth.go/Refresh, error writing error-response when decode main request", "error", err)
		}
		return
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		a.log.ErrorContext(r.Context(), "controller/auth.go/Refresh, error decode extra request", "error", err)

		if err = writeJSON.WriteDataJSON(w, http.StatusBadRequest, response.NewErrorResponse("incorrect data", response.ErrorIncorrectDataWhenAttemptingToDecode)); err != nil {
			a.log.ErrorContext(r.Context(), "controller/auth.go/Refresh, error writing error-response when decode extra request", "error", err)
		}
		return
	}

	accessToken, refreshToken, err := a.AuthService.GetTokensByAccessToken(r.Context(), req.AccessToken)
	if err != nil {
		if errors.Is(err, auth.ErrorAccessTokenInvalid) {
			if err = writeJSON.WriteDataJSON(w, http.StatusBadRequest, response.NewErrorResponse(err.Error(), response.ErrorTokenInvalid)); err != nil {
				a.log.ErrorContext(r.Context(), "controller/auth.go/Refresh, error writing error-response when attempting refresh tokens, token invalid", "error", err)
			}
			return
		}
		if errors.Is(err, auth.ErrorRefreshTokenNotFound) {
			if err = writeJSON.WriteDataJSON(w, http.StatusNotFound, response.NewErrorResponse(err.Error(), response.ErrorTokenNotFound)); err != nil {
				a.log.ErrorContext(r.Context(), "controller/auth.go/Refresh, error writing error-response when attempting refresh tokens, token not found", "error", err)
			}
			return
		}
		a.log.ErrorContext(r.Context(), "controller/auth.go/Refresh, failed to refresh token", "error", err)
		if err = writeJSON.WriteDataJSON(w, http.StatusInternalServerError, response.NewErrorResponse("unknown error", response.ErrorUnknown)); err != nil {
			a.log.ErrorContext(r.Context(), "controller/auth.go/Refresh, error writing error-response when attempting refresh tokens", "error", err)
		}
		return
	}
	if err := writeJSON.WriteDataJSON(w, http.StatusOK, response.NewOkResponse(&response.TokensResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})); err != nil {
		a.log.ErrorContext(r.Context(), "controller/auth.go/Refresh, error writing success-response when write OK response", "error", err)
	}
	return
}

func (a *Auth) Parse(w http.ResponseWriter, r *http.Request) {
	var req request.ParseRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		a.log.ErrorContext(r.Context(), "controller/auth.go/Parse, error decode main request", "error", err)

		if err = writeJSON.WriteDataJSON(w, http.StatusBadRequest, response.NewErrorResponse("unknown error", response.ErrorUnknown)); err != nil {
			a.log.ErrorContext(r.Context(), "controller/auth.go/Parse, error writing error-response when decode main request", "error", err)
		}
		return
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		a.log.ErrorContext(r.Context(), "controller/auth.go/Parse, error decode extra request", "error", err)

		if err = writeJSON.WriteDataJSON(w, http.StatusBadRequest, response.NewErrorResponse("incorrect data", response.ErrorIncorrectDataWhenAttemptingToDecode)); err != nil {
			a.log.ErrorContext(r.Context(), "controller/auth.go/Parse, error writing error-response when decode extra request", "error", err)
		}
		return
	}

	accesstoken, err := a.AuthService.ParseAccessToken(r.Context(), req.Secret, req.AccessToken)
	if err != nil {
		if errors.Is(err, auth.ErrorInvalidSecret) || errors.Is(err, auth.ErrorAccessTokenInvalid) {
			if err = writeJSON.WriteDataJSON(w, http.StatusBadRequest, response.NewErrorResponse(err.Error(), response.ErrorTokenInvalid)); err != nil {
				a.log.ErrorContext(r.Context(), "controller/auth.go/Parse, error writing error-response when attempting parse access token, token invalid or wrong secret", "error", err)
			}
			return
		}
		if errors.Is(err, auth.ErrorRefreshTokenNotFound) {
			if err = writeJSON.WriteDataJSON(w, http.StatusNotFound, response.NewErrorResponse(err.Error(), response.ErrorTokenNotFound)); err != nil {
				a.log.ErrorContext(r.Context(), "controller/auth.go/Parse, error writing error-response when attempting parse access token, token not found", "error", err)
			}
			return
		}
		a.log.ErrorContext(r.Context(), "controller/auth.go/Parse, failed to parse token", "error", err)
		if err = writeJSON.WriteDataJSON(w, http.StatusInternalServerError, response.NewErrorResponse("unknown error", response.ErrorUnknown)); err != nil {
			a.log.ErrorContext(r.Context(), "controller/auth.go/Parse, error writing error-response when attempting parse token", "error", err)
		}
		return
	}

	if err := writeJSON.WriteDataJSON(w, http.StatusOK, response.NewOkResponse(&response.AccessTokenResponse{
		UserID:         accesstoken.UserID,
		SessionUUID:    accesstoken.SessionUUID,
		Value:          accesstoken.Value,
		IssuedAt:       accesstoken.IssuedAt,
		ExpiredAt:      accesstoken.ExpiredAt,
		RefreshTokenID: accesstoken.RefreshTokenID,
	})); err != nil {
		a.log.ErrorContext(r.Context(), "controller/auth.go/Parse, error writing success-response when write OK response", "error", err)
	}
	return

}
