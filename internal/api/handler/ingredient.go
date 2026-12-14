package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kaszta1274/macrorecipe/internal/api/request"
	"github.com/kaszta1274/macrorecipe/internal/api/response"
	"github.com/kaszta1274/macrorecipe/internal/auth"
	"github.com/kaszta1274/macrorecipe/internal/database"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
)

type Ingredient struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	Protein       float32   `json:"protein"`
	Fat           float32   `json:"fat"`
	Carbohydrates float32   `json:"carbohydrates"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type PendingIngredient struct {
	Ingredient
	SuggestedBy         *uuid.UUID `json:"suggested_by"`
	SuggestedByUsername *string    `json:"suggested_by_username"`
}

type IngredientRequest struct {
	Name          string  `json:"name" validate:"required,min=2,max=100"`
	Protein       float32 `json:"protein" validate:"gte=0,lte=100"`
	Fat           float32 `json:"fat" validate:"gte=0,lte=100"`
	Carbohydrates float32 `json:"carbohydrates" validate:"gte=0,lte=100"`
}

type IngredientHandler struct {
	DB          *database.Queries
	TokenSecret string
}

func NewIngredientHandler(db *database.Queries, tokenSecret string) *IngredientHandler {
	return &IngredientHandler{
		DB:          db,
		TokenSecret: tokenSecret,
	}
}

func (h *IngredientHandler) CreateIngredient(w http.ResponseWriter, r *http.Request) {
	params := IngredientRequest{}
	if err := request.DecodeJSON(w, r, &params); err != nil {
		response.RespondWithError(w, r, http.StatusBadRequest, err.Error(), err)
		return
	}
	if params.Protein+params.Fat+params.Carbohydrates > 100.0 {
		response.RespondWithError(w, r, http.StatusBadRequest, "sum of macronutrients cannot exceed 100g per 100g", nil)
		return
	}

	ingredient, err := h.DB.CreateIngredient(r.Context(), database.CreateIngredientParams{
		Name:          params.Name,
		Protein:       params.Protein,
		Fat:           params.Fat,
		Carbohydrates: params.Carbohydrates,
	})
	pqErr := pq.As(err, pqerror.UniqueViolation)
	if pqErr != nil {
		response.RespondWithError(w, r, http.StatusConflict, "ingredient with this name exists", nil)
		return
	}
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not create ingredient", err)
		return
	}

	response.RespondWithJSON(
		w,
		http.StatusCreated,
		toIngredient(ingredient),
	)
}

func (h *IngredientHandler) CreateIngredientSuggestion(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		response.RespondWithError(w, r, http.StatusUnauthorized, "could not get user id", nil)
		return
	}

	params := IngredientRequest{}
	if err := request.DecodeJSON(w, r, &params); err != nil {
		response.RespondWithError(w, r, http.StatusBadRequest, err.Error(), err)
		return
	}
	if params.Protein+params.Fat+params.Carbohydrates > 100.0 {
		response.RespondWithError(w, r, http.StatusBadRequest, "sum of macronutrients cannot exceed 100g per 100g", nil)
		return
	}

	ingredient, err := h.DB.CreateIngredientSuggestion(r.Context(), database.CreateIngredientSuggestionParams{
		Name:          params.Name,
		Protein:       params.Protein,
		Fat:           params.Fat,
		Carbohydrates: params.Carbohydrates,
		SuggestedBy:   uuid.NullUUID{UUID: userID, Valid: true},
	})
	if pqErr := pq.As(err, pqerror.UniqueViolation); pqErr != nil {
		response.RespondWithError(w, r, http.StatusConflict, "ingredient with this name already exists or is pending review", nil)
		return
	}
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not create ingredient suggestion", err)
		return
	}

	response.RespondWithJSON(w, http.StatusCreated, toIngredient(ingredient))
}

func (h *IngredientHandler) ListPendingIngredients(w http.ResponseWriter, r *http.Request) {
	p := request.ParsePagination(r)

	rows, err := h.DB.ListPendingIngredients(r.Context(), database.ListPendingIngredientsParams{
		Limit:  int32(p.Limit + 1),
		Offset: int32(p.Offset),
	})
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not list pending ingredients", err)
		return
	}

	response.RespondWithJSON(w, http.StatusOK, newPage(rows, p, toPendingIngredient))
}

func (h *IngredientHandler) ApproveIngredient(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.RespondWithError(w, r, http.StatusBadRequest, "invalid request", nil)
		return
	}

	ingredientID, err := uuid.Parse(id)
	if err != nil {
		response.RespondWithError(w, r, http.StatusBadRequest, "invalid ingredient id format", err)
		return
	}

	ingredient, err := h.DB.ApproveIngredient(r.Context(), ingredientID)
	if errors.Is(err, sql.ErrNoRows) {
		response.RespondWithError(w, r, http.StatusNotFound, "pending ingredient not found", nil)
		return
	}
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not approve ingredient", err)
		return
	}

	response.RespondWithJSON(w, http.StatusOK, toIngredient(ingredient))
}

func (h *IngredientHandler) GetIngredientById(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.RespondWithError(w, r, http.StatusBadRequest, "invalid request", nil)
		return
	}

	ingredientId, err := uuid.Parse(id)
	if err != nil {
		response.RespondWithError(w, r, http.StatusBadRequest, "invalid ingredient id format", err)
		return
	}

	ingredient, err := h.DB.GetIngredientById(r.Context(), ingredientId)
	if errors.Is(err, sql.ErrNoRows) {
		response.RespondWithError(w, r, http.StatusNotFound, "ingredient not found", nil)
		return
	}
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not get ingredient", err)
		return
	}

	response.RespondWithJSON(
		w,
		http.StatusOK,
		toIngredient(ingredient),
	)
}

func (h *IngredientHandler) ListIngredients(w http.ResponseWriter, r *http.Request) {
	p := request.ParsePagination(r)

	ingredients, err := h.DB.ListIngredients(r.Context(), database.ListIngredientsParams{
		Limit:       int32(p.Limit + 1),
		Offset:      int32(p.Offset),
		SearchQuery: p.Query,
	})
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not list ingredients", err)
		return
	}

	response.RespondWithJSON(w, http.StatusOK, newPage(ingredients, p, toIngredient))
}

func (h *IngredientHandler) UpdateIngredient(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.RespondWithError(w, r, http.StatusBadRequest, "invalid request", nil)
		return
	}

	ingredientId, err := uuid.Parse(id)
	if err != nil {
		response.RespondWithError(w, r, http.StatusBadRequest, "invalid ingredient id format", err)
		return
	}

	params := IngredientRequest{}
	if err := request.DecodeJSON(w, r, &params); err != nil {
		response.RespondWithError(w, r, http.StatusBadRequest, err.Error(), err)
		return
	}
	if params.Protein+params.Fat+params.Carbohydrates > 100.0 {
		response.RespondWithError(w, r, http.StatusBadRequest, "sum of macronutrients cannot exceed 100g per 100g", nil)
		return
	}

	updatedIngredient, err := h.DB.UpdateIngredient(r.Context(), database.UpdateIngredientParams{
		ID:            ingredientId,
		Name:          params.Name,
		Protein:       params.Protein,
		Fat:           params.Fat,
		Carbohydrates: params.Carbohydrates,
	})
	pqErr := pq.As(err, pqerror.UniqueViolation)
	if pqErr != nil {
		response.RespondWithError(w, r, http.StatusConflict, "ingredient with this name exists", nil)
		return
	}
	if errors.Is(err, sql.ErrNoRows) {
		response.RespondWithError(w, r, http.StatusNotFound, "ingredient not found", nil)
		return
	}
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not update ingredient", err)
		return
	}

	response.RespondWithJSON(w, http.StatusOK, toIngredient(updatedIngredient))
}

func (h *IngredientHandler) DeleteIngredient(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.RespondWithError(w, r, http.StatusBadRequest, "invalid request", nil)
		return
	}

	ingredientId, err := uuid.Parse(id)
	if err != nil {
		response.RespondWithError(w, r, http.StatusBadRequest, "invalid ingredient id format", err)
		return
	}

	err = h.DB.DeleteIngredient(r.Context(), ingredientId)
	if err != nil {
		response.RespondWithError(w, r, http.StatusInternalServerError, "could not delete ingredient", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func toIngredient(ingredient database.Ingredient) Ingredient {
	return Ingredient{
		ID:            ingredient.ID,
		Name:          ingredient.Name,
		Protein:       ingredient.Protein,
		Fat:           ingredient.Fat,
		Carbohydrates: ingredient.Carbohydrates,
		CreatedAt:     ingredient.CreatedAt,
		UpdatedAt:     ingredient.UpdatedAt,
	}
}

func toPendingIngredient(row database.ListPendingIngredientsRow) PendingIngredient {
	var suggestedBy *uuid.UUID
	if row.SuggestedBy.Valid {
		id := row.SuggestedBy.UUID
		suggestedBy = &id
	}
	return PendingIngredient{
		Ingredient: Ingredient{
			ID:            row.ID,
			Name:          row.Name,
			Protein:       row.Protein,
			Fat:           row.Fat,
			Carbohydrates: row.Carbohydrates,
			CreatedAt:     row.CreatedAt,
			UpdatedAt:     row.UpdatedAt,
		},
		SuggestedBy:         suggestedBy,
		SuggestedByUsername: nullStringPtr(row.SuggestedByUsername),
	}
}
