package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kaszta1274/macrorecipe/internal/api/request"
	"github.com/kaszta1274/macrorecipe/internal/api/response"
	"github.com/kaszta1274/macrorecipe/internal/auth"
	"github.com/kaszta1274/macrorecipe/internal/database"
	"github.com/kaszta1274/macrorecipe/internal/storage"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
)

type User struct {
	ID        uuid.UUID         `json:"id"`
	Email     string            `json:"email"`
	Username  string            `json:"username"`
	Role      database.UserRole `json:"role"`
	AvatarURL *string           `json:"avatar_url"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

type UserSummary struct {
	ID        uuid.UUID `json:"id"`
	Username  string    `json:"username"`
	AvatarURL *string   `json:"avatar_url"`
}

type UserPublicProfile struct {
	ID             uuid.UUID `json:"id"`
	Username       string    `json:"username"`
	AvatarURL      *string   `json:"avatar_url"`
	RecipesCount   int64     `json:"recipes_count"`
	LikesCount     int64     `json:"likes_count"`
	FollowersCount int64     `json:"followers_count"`
	FollowingCount int64     `json:"following_count"`
	FollowedByMe   bool      `json:"followed_by_me"`
	CreatedAt      time.Time `json:"created_at"`
}

type UserCreateRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Username string `json:"username" validate:"required,alphanum,min=3,max=30"`
	Password string `json:"password" validate:"required,min=8,max=128"`
}

type UserLoginRequest struct {
	Email    string `json:"email" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type UserUpdateRequest struct {
	Username string `json:"username" validate:"required,alphanum,min=3,max=30"`
}

type UserUpdatePasswordRequest struct {
	Password    string `json:"password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required"`
}

type UserDeleteRequest struct {
	Password string `json:"password" validate:"required"`
}

const (
	accessTokenTTL    = 15 * time.Minute
	refreshTokenTTL   = 30 * 24 * time.Hour
	refreshCookieName = "refresh_token"
	refreshCookiePath = "/api/auth"
)

type UserLoginResponse struct {
	User
	Token string `json:"token"`
}

type UserHandler struct {
	DB           *database.Queries
	TokenSecret  string
	Storage      *storage.LocalStorage
	CookieSecure bool
}

func NewUserHandler(db *database.Queries, tokenSecret string, store *storage.LocalStorage, cookieSecure bool) *UserHandler {
	return &UserHandler{
		DB:           db,
		TokenSecret:  tokenSecret,
		Storage:      store,
		CookieSecure: cookieSecure,
	}
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	params := UserCreateRequest{}
	if err := request.DecodeJSON(w, r, &params); err != nil {
		response.RespondWithError(w, r, http.StatusBadRequest, err.Error(), err)
		return
	}

	hashedPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not hash password", err)
		return
	}

	email := strings.ToLower(strings.TrimSpace(params.Email))

	user, err := h.DB.CreateUser(r.Context(), database.CreateUserParams{
		Email:        email,
		Username:     params.Username,
		PasswordHash: hashedPassword,
		Role:         database.UserRoleUser,
	})
	if pqErr := pq.As(err, pqerror.UniqueViolation); pqErr != nil {
		if pqErr.Constraint == "users_email_key" {
			response.RespondWithError(w, r, http.StatusConflict, "email already registered", nil)
			return
		}
		if pqErr.Constraint == "users_username_key" {
			response.RespondWithError(w, r, http.StatusConflict, "username already taken", nil)
			return
		}
		response.RespondWithError(w, r, http.StatusConflict, "user already exists", nil)
		return
	}
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not create user", err)
		return
	}

	response.RespondWithJSON(w, http.StatusCreated, User{
		ID:        user.ID,
		Email:     user.Email,
		Username:  user.Username,
		Role:      user.Role,
		AvatarURL: nullStringPtr(user.AvatarUrl),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	})
}

func (h *UserHandler) LoginUser(w http.ResponseWriter, r *http.Request) {
	params := UserLoginRequest{}
	if err := request.DecodeJSON(w, r, &params); err != nil {
		response.RespondWithError(w, r, http.StatusBadRequest, err.Error(), err)
		return
	}

	email := strings.ToLower(strings.TrimSpace(params.Email))

	user, err := h.DB.GetUserByEmail(r.Context(), email)
	if errors.Is(err, sql.ErrNoRows) {
		response.RespondWithError(w, r, http.StatusUnauthorized, "incorrect email or password", nil)
		return
	}
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not process login", err)
		return
	}

	match, err := auth.VerifyPasswordHash(params.Password, user.PasswordHash)
	if err != nil || !match {
		response.RespondWithError(w, r, http.StatusUnauthorized, "incorrect email or password", err)
		return
	}

	h.issueSession(w, r, toUser(user))
}

func (h *UserHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(refreshCookieName)
	if err != nil || cookie.Value == "" {
		response.RespondWithError(w, r, http.StatusUnauthorized, "missing refresh token", nil)
		return
	}

	tokenHash := auth.HashRefreshToken(cookie.Value)
	row, err := h.DB.GetRefreshTokenWithUser(r.Context(), tokenHash)
	if errors.Is(err, sql.ErrNoRows) {
		h.clearRefreshCookie(w)
		response.RespondWithError(w, r, http.StatusUnauthorized, "invalid refresh token", nil)
		return
	}
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not verify refresh token", err)
		return
	}

	if row.RevokedAt.Valid {
		// Replay of an already-revoked token indicates possible theft; revoke all sessions for this user.
		revokeErr := h.DB.RevokeAllUserRefreshTokens(r.Context(), row.UserID)
		h.clearRefreshCookie(w)
		response.RespondWithError(w, r, http.StatusUnauthorized, "invalid refresh token", revokeErr)
		return
	}
	if time.Now().After(row.ExpiresAt) {
		h.clearRefreshCookie(w)
		response.RespondWithError(w, r, http.StatusUnauthorized, "refresh token expired", nil)
		return
	}

	if _, err := h.DB.RevokeRefreshToken(r.Context(), tokenHash); errors.Is(err, sql.ErrNoRows) {
		h.clearRefreshCookie(w)
		response.RespondWithError(w, r, http.StatusUnauthorized, "invalid refresh token", nil)
		return
	} else if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not rotate refresh token", err)
		return
	}

	h.issueSession(w, r, User{
		ID:        row.UserID,
		Email:     row.Email,
		Username:  row.Username,
		Role:      row.Role,
		AvatarURL: nullStringPtr(row.AvatarUrl),
		CreatedAt: row.UserCreatedAt,
		UpdatedAt: row.UserUpdatedAt,
	})
}

func (h *UserHandler) LogoutUser(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(refreshCookieName); err == nil && cookie.Value != "" {
		_, err := h.DB.RevokeRefreshToken(r.Context(), auth.HashRefreshToken(cookie.Value))
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			response.RespondWithError(w, r, http.StatusInternalServerError, "could not revoke refresh token", err)
			return
		}
	}

	h.clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *UserHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userId, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		response.RespondWithError(w, r, http.StatusUnauthorized, "could not get user id", nil)
		return
	}

	user, err := h.DB.GetUserById(r.Context(), userId)
	if errors.Is(err, sql.ErrNoRows) {
		response.RespondWithError(w, r, http.StatusNotFound, "user not found", nil)
		return
	}
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not get user", err)
		return
	}

	response.RespondWithJSON(w, http.StatusOK, toUser(user))
}

func (h *UserHandler) GetUserById(w http.ResponseWriter, r *http.Request) {
	viewerID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		response.RespondWithError(w, r, http.StatusUnauthorized, "could not get user id", nil)
		return
	}

	id := chi.URLParam(r, "id")
	if id == "" {
		response.RespondWithError(w, r, http.StatusBadRequest, "invalid request", nil)
		return
	}

	userId, err := uuid.Parse(id)
	if err != nil {
		response.RespondWithError(w, r, http.StatusBadRequest, "invalid user id format", err)
		return
	}

	profile, err := h.DB.GetUserPublicProfileById(r.Context(), database.GetUserPublicProfileByIdParams{
		ViewerID: viewerID,
		ID:       userId,
	})
	if errors.Is(err, sql.ErrNoRows) {
		response.RespondWithError(w, r, http.StatusNotFound, "user not found", nil)
		return
	}
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not get user", err)
		return
	}

	response.RespondWithJSON(w, http.StatusOK, toUserPublicProfile(profile))
}

func (h *UserHandler) UpdateUsername(w http.ResponseWriter, r *http.Request) {
	params := UserUpdateRequest{}
	if err := request.DecodeJSON(w, r, &params); err != nil {
		response.RespondWithError(w, r, http.StatusBadRequest, err.Error(), err)
		return
	}

	userId, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		response.RespondWithError(w, r, http.StatusUnauthorized, "could not get user id", nil)
		return
	}

	updatedUser, err := h.DB.UpdateUser(r.Context(), database.UpdateUserParams{
		ID:       userId,
		Username: params.Username,
	})
	if pqErr := pq.As(err, pqerror.UniqueViolation); pqErr != nil {
		response.RespondWithError(w, r, http.StatusConflict, "user with this username exists", nil)
		return
	}
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not update user", err)
		return
	}

	response.RespondWithJSON(w, http.StatusOK, User{
		ID:        updatedUser.ID,
		Email:     updatedUser.Email,
		Username:  updatedUser.Username,
		Role:      updatedUser.Role,
		AvatarURL: nullStringPtr(updatedUser.AvatarUrl),
		CreatedAt: updatedUser.CreatedAt,
		UpdatedAt: updatedUser.UpdatedAt,
	})
}

func (h *UserHandler) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	params := UserUpdatePasswordRequest{}
	if err := request.DecodeJSON(w, r, &params); err != nil {
		response.RespondWithError(w, r, http.StatusBadRequest, err.Error(), err)
		return
	}

	userId, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		response.RespondWithError(w, r, http.StatusUnauthorized, "could not get user id", nil)
		return
	}

	user, err := h.DB.GetUserById(r.Context(), userId)
	if errors.Is(err, sql.ErrNoRows) {
		response.RespondWithError(w, r, http.StatusNotFound, "user not found", nil)
		return
	}
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not get user", err)
		return
	}

	match, err := auth.VerifyPasswordHash(params.Password, user.PasswordHash)
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not verify password", err)
		return
	}
	if !match {
		response.RespondWithError(w, r, http.StatusUnauthorized, "invalid credentials", nil)
		return
	}

	hashedNewPassword, err := auth.HashPassword(params.NewPassword)
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not hash password", err)
		return
	}

	updatedUser, err := h.DB.UpdateUserPassword(r.Context(), database.UpdateUserPasswordParams{
		ID:           user.ID,
		PasswordHash: hashedNewPassword,
	})
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not update user", err)
		return
	}

	if err := h.DB.RevokeAllUserRefreshTokens(r.Context(), user.ID); err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not revoke refresh tokens", err)
		return
	}
	h.clearRefreshCookie(w)

	response.RespondWithJSON(w, http.StatusOK, User{
		ID:        updatedUser.ID,
		Email:     updatedUser.Email,
		Username:  updatedUser.Username,
		Role:      updatedUser.Role,
		AvatarURL: nullStringPtr(updatedUser.AvatarUrl),
		CreatedAt: updatedUser.CreatedAt,
		UpdatedAt: updatedUser.UpdatedAt,
	})
}

func (h *UserHandler) UpdateAvatar(w http.ResponseWriter, r *http.Request) {
	userId, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		response.RespondWithError(w, r, http.StatusUnauthorized, "could not get user id", nil)
		return
	}

	user, err := h.DB.GetUserById(r.Context(), userId)
	if errors.Is(err, sql.ErrNoRows) {
		response.RespondWithError(w, r, http.StatusNotFound, "user not found", nil)
		return
	}
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not get user", err)
		return
	}

	newURL, ok := saveImageOrRespond(w, r, h.Storage, "avatars")
	if !ok {
		return
	}

	updated, err := h.DB.UpdateUserAvatar(r.Context(), database.UpdateUserAvatarParams{
		ID:        user.ID,
		AvatarUrl: sql.NullString{String: newURL, Valid: true},
	})
	if err != nil {
		deleteImageBestEffort(r.Context(), h.Storage, newURL)
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not update avatar", err)
		return
	}

	if user.AvatarUrl.Valid {
		deleteImageBestEffort(r.Context(), h.Storage, user.AvatarUrl.String)
	}

	response.RespondWithJSON(w, http.StatusOK, map[string]*string{
		"avatar_url": nullStringPtr(updated.AvatarUrl),
	})
}

func (h *UserHandler) DeleteAvatar(w http.ResponseWriter, r *http.Request) {
	userId, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		response.RespondWithError(w, r, http.StatusUnauthorized, "could not get user id", nil)
		return
	}

	user, err := h.DB.GetUserById(r.Context(), userId)
	if errors.Is(err, sql.ErrNoRows) {
		response.RespondWithError(w, r, http.StatusNotFound, "user not found", nil)
		return
	}
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not get user", err)
		return
	}

	if _, err := h.DB.UpdateUserAvatar(r.Context(), database.UpdateUserAvatarParams{
		ID:        user.ID,
		AvatarUrl: sql.NullString{},
	}); err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not delete avatar", err)
		return
	}

	if user.AvatarUrl.Valid {
		deleteImageBestEffort(r.Context(), h.Storage, user.AvatarUrl.String)
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	params := UserDeleteRequest{}
	if err := request.DecodeJSON(w, r, &params); err != nil {
		response.RespondWithError(w, r, http.StatusBadRequest, err.Error(), err)
		return
	}

	userId, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		response.RespondWithError(w, r, http.StatusUnauthorized, "could not get user id", nil)
		return
	}

	user, err := h.DB.GetUserById(r.Context(), userId)
	if errors.Is(err, sql.ErrNoRows) {
		response.RespondWithError(w, r, http.StatusNotFound, "user not found", nil)
		return
	}
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not get user", err)
		return
	}

	match, err := auth.VerifyPasswordHash(params.Password, user.PasswordHash)
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not verify password", err)
		return
	}
	if !match {
		response.RespondWithError(w, r, http.StatusUnauthorized, "invalid credentials", nil)
		return
	}

	err = h.DB.DeleteUser(r.Context(), userId)
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not delete user", err)
		return
	}
	if user.AvatarUrl.Valid {
		deleteImageBestEffort(r.Context(), h.Storage, user.AvatarUrl.String)
	}

	h.clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *UserHandler) issueSession(w http.ResponseWriter, r *http.Request, user User) {
	rawToken, tokenHash, err := auth.GenerateRefreshToken()
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not create refresh token", err)
		return
	}

	expiresAt := time.Now().UTC().Add(refreshTokenTTL)
	if err := h.DB.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		TokenHash: tokenHash,
		UserID:    user.ID,
		ExpiresAt: expiresAt,
	}); err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not store refresh token", err)
		return
	}

	accessToken, err := auth.MakeJWTWithRole(user.ID, user.Role, h.TokenSecret, accessTokenTTL)
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not create access token", err)
		return
	}

	h.setRefreshCookie(w, rawToken, expiresAt)
	response.RespondWithJSON(w, http.StatusOK, UserLoginResponse{
		User:  user,
		Token: accessToken,
	})
}

func (h *UserHandler) setRefreshCookie(w http.ResponseWriter, raw string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    raw,
		Path:     refreshCookiePath,
		Expires:  expiresAt,
		MaxAge:   int(refreshTokenTTL.Seconds()),
		HttpOnly: true,
		Secure:   h.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *UserHandler) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     refreshCookiePath,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func toUser(user database.User) User {
	return User{
		ID:        user.ID,
		Email:     user.Email,
		Username:  user.Username,
		Role:      user.Role,
		AvatarURL: nullStringPtr(user.AvatarUrl),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func toUserPublicProfile(p database.GetUserPublicProfileByIdRow) UserPublicProfile {
	return UserPublicProfile{
		ID:             p.ID,
		Username:       p.Username,
		AvatarURL:      nullStringPtr(p.AvatarUrl),
		RecipesCount:   p.RecipesCount,
		LikesCount:     p.LikesCount,
		FollowersCount: p.FollowersCount,
		FollowingCount: p.FollowingCount,
		FollowedByMe:   p.FollowedByMe,
		CreatedAt:      p.CreatedAt,
	}
}
