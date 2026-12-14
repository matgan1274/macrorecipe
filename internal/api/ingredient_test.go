package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/kaszta1274/macrorecipe/internal/api/handler"
)

func TestIngredients(t *testing.T) {
	requireTestDB(t)

	aliceToken := mustToken(t, testSeed.Users[0])
	adminToken := mustToken(t, testSeed.Admin)
	chicken := testSeed.Ingredients["Chicken Breast"]

	tofuReq := handler.IngredientRequest{
		Name:          "Tofu",
		Protein:       15.0,
		Fat:           8.0,
		Carbohydrates: 2.0,
	}
	updateReq := handler.IngredientRequest{
		Name:          "Chicken Thigh",
		Protein:       26.0,
		Fat:           10.0,
		Carbohydrates: 0.0,
	}

	cases := []struct {
		name       string
		method     string
		path       string
		token      string
		body       any
		wantStatus int
		check      func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			"user get",
			http.MethodGet, "/api/ingredients/" + chicken.ID.String(), aliceToken, nil,
			http.StatusOK,
			assertIngredient(chicken.ID, chicken.Name, chicken.Protein, chicken.Fat, chicken.Carbohydrates),
		},
		{
			"get missing",
			http.MethodGet, "/api/ingredients/" + uuid.NewString(), aliceToken, nil,
			http.StatusNotFound, nil,
		},
		{
			"list all",
			http.MethodGet, "/api/ingredients?limit=50", aliceToken, nil,
			http.StatusOK,
			assertIngredientPage(len(testSeed.Ingredients), 1, 50, false),
		},
		{
			"list paginated first page",
			http.MethodGet, "/api/ingredients?page=1&limit=5", aliceToken, nil,
			http.StatusOK,
			assertIngredientPage(5, 1, 5, true),
		},
		{
			"list paginated last page",
			http.MethodGet, "/api/ingredients?page=3&limit=5", aliceToken, nil,
			http.StatusOK,
			assertIngredientPage(2, 3, 5, false),
		},
		{
			"list filtered by query",
			http.MethodGet, "/api/ingredients?query=Chicken", aliceToken, nil,
			http.StatusOK,
			func(t *testing.T, rec *httptest.ResponseRecorder) {
				got := decodeJSON[handler.Page[handler.Ingredient]](t, rec)
				if len(got.Items) != 1 || got.Items[0].Name != chicken.Name || got.HasMore {
					t.Fatalf("filtered ingredients = %+v, want [%q] with has_more=false", got, chicken.Name)
				}
			},
		},
		{
			"admin create",
			http.MethodPost, "/api/admin/ingredients", adminToken, tofuReq,
			http.StatusCreated,
			assertIngredient(uuid.Nil, tofuReq.Name, tofuReq.Protein, tofuReq.Fat, tofuReq.Carbohydrates),
		},
		{
			"admin create duplicate",
			http.MethodPost, "/api/admin/ingredients", adminToken,
			handler.IngredientRequest{Name: chicken.Name, Protein: 30, Fat: 3, Carbohydrates: 0},
			http.StatusConflict, nil,
		},
		{
			"user create forbidden",
			http.MethodPost, "/api/admin/ingredients", aliceToken, tofuReq,
			http.StatusForbidden, nil,
		},
		{
			"admin update",
			http.MethodPut, "/api/admin/ingredients/" + chicken.ID.String(), adminToken, updateReq,
			http.StatusOK,
			assertIngredient(chicken.ID, updateReq.Name, updateReq.Protein, updateReq.Fat, updateReq.Carbohydrates),
		},
		{
			"admin update duplicate name",
			http.MethodPut, "/api/admin/ingredients/" + chicken.ID.String(), adminToken,
			handler.IngredientRequest{Name: "White Rice", Protein: 10, Fat: 1, Carbohydrates: 50},
			http.StatusConflict, nil,
		},
		{
			"admin update missing",
			http.MethodPut, "/api/admin/ingredients/" + uuid.NewString(), adminToken, updateReq,
			http.StatusNotFound, nil,
		},
		{
			"user update forbidden",
			http.MethodPut, "/api/admin/ingredients/" + chicken.ID.String(), aliceToken, updateReq,
			http.StatusForbidden, nil,
		},
		{
			"admin delete",
			http.MethodDelete, "/api/admin/ingredients/" + chicken.ID.String(), adminToken, nil,
			http.StatusNoContent, nil,
		},
		{
			"user delete forbidden",
			http.MethodDelete, "/api/admin/ingredients/" + chicken.ID.String(), aliceToken, nil,
			http.StatusForbidden, nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			router := newTestRouter(t)

			rec := doJSON(t, router, tc.method, tc.path, tc.token, tc.body)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tc.wantStatus, rec.Body.String())
			}
			if tc.wantStatus >= 400 {
				assertErrorJSON(t, rec)
			} else if tc.wantStatus == http.StatusNoContent && rec.Body.Len() != 0 {
				t.Fatalf("expected empty body for 204, got %q", rec.Body.String())
			}
			if tc.check != nil {
				tc.check(t, rec)
			}
		})
	}
}

func assertIngredientPage(wantLen, wantPage, wantLimit int, wantHasMore bool) func(*testing.T, *httptest.ResponseRecorder) {
	return func(t *testing.T, rec *httptest.ResponseRecorder) {
		t.Helper()
		got := decodeJSON[handler.Page[handler.Ingredient]](t, rec)
		if len(got.Items) != wantLen || got.Page != wantPage || got.Limit != wantLimit || got.HasMore != wantHasMore {
			t.Fatalf("got (len=%d page=%d limit=%d has_more=%v), want (%d, %d, %d, %v)", len(got.Items), got.Page, got.Limit, got.HasMore, wantLen, wantPage, wantLimit, wantHasMore)
		}
	}
}

func assertIngredient(wantID uuid.UUID, wantName string, wantProtein, wantFat, wantCarbs float32) func(*testing.T, *httptest.ResponseRecorder) {
	return func(t *testing.T, rec *httptest.ResponseRecorder) {
		t.Helper()
		got := decodeJSON[handler.Ingredient](t, rec)
		if wantID != uuid.Nil && got.ID != wantID {
			t.Fatalf("id = %s, want %s", got.ID, wantID)
		}
		if got.ID == uuid.Nil {
			t.Fatal("expected non-nil ingredient id")
		}
		if got.Name != wantName {
			t.Fatalf("name = %q, want %q", got.Name, wantName)
		}
		if got.Protein != wantProtein || got.Fat != wantFat || got.Carbohydrates != wantCarbs {
			t.Fatalf("macros = (%v, %v, %v), want (%v, %v, %v)", got.Protein, got.Fat, got.Carbohydrates, wantProtein, wantFat, wantCarbs)
		}
	}
}

func TestIngredientSuggestions(t *testing.T) {
	requireTestDB(t)

	alice := testSeed.Users[0]
	aliceToken := mustToken(t, alice)
	adminToken := mustToken(t, testSeed.Admin)
	aliceRecipe := testSeed.Recipes[0]
	chicken := testSeed.Ingredients["Chicken Breast"]

	req := handler.IngredientRequest{
		Name:          "Edamame",
		Protein:       11.9,
		Fat:           5.2,
		Carbohydrates: 8.9,
	}

	t.Run("suggest, hidden until approved, then approved and usable", func(t *testing.T) {
		router := newTestRouter(t)

		// User submits suggestion
		rec := doJSON(t, router, http.MethodPost, "/api/ingredients/suggestions", aliceToken, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("suggest status = %d, want 201; body = %s", rec.Code, rec.Body.String())
		}
		suggested := decodeJSON[handler.Ingredient](t, rec)
		if suggested.Name != req.Name || suggested.Protein != req.Protein {
			t.Fatalf("suggested = %+v, want %+v", suggested, req)
		}

		// Hidden from public get, public list, and recipe attachment
		if rec := doJSON(t, router, http.MethodGet, "/api/ingredients/"+suggested.ID.String(), aliceToken, nil); rec.Code != http.StatusNotFound {
			t.Fatalf("get unapproved status = %d, want 404", rec.Code)
		}
		listRec := doJSON(t, router, http.MethodGet, "/api/ingredients?query=Edamame", aliceToken, nil)
		if listRec.Code != http.StatusOK {
			t.Fatalf("list status = %d, want 200", listRec.Code)
		}
		if page := decodeJSON[handler.Page[handler.Ingredient]](t, listRec); len(page.Items) != 0 {
			t.Fatalf("unapproved ingredient leaked into public list: %+v", page.Items)
		}
		attachRec := doJSON(t, router, http.MethodPost, "/api/recipes/"+aliceRecipe.ID.String()+"/ingredients", aliceToken,
			handler.RecipeIngredientCreateRequest{IngredientID: suggested.ID, Amount: 100})
		if attachRec.Code != http.StatusNotFound {
			t.Fatalf("attach unapproved status = %d, want 404; body = %s", attachRec.Code, attachRec.Body.String())
		}

		// Regular user forbidden from admin pending/approve endpoints
		if rec := doJSON(t, router, http.MethodGet, "/api/admin/ingredients/pending", aliceToken, nil); rec.Code != http.StatusForbidden {
			t.Fatalf("user pending status = %d, want 403", rec.Code)
		}
		if rec := doJSON(t, router, http.MethodPatch, "/api/admin/ingredients/"+suggested.ID.String()+"/approve", aliceToken, nil); rec.Code != http.StatusForbidden {
			t.Fatalf("user approve status = %d, want 403", rec.Code)
		}

		// Admin sees suggestion in pending list with suggester metadata
		pendingRec := doJSON(t, router, http.MethodGet, "/api/admin/ingredients/pending", adminToken, nil)
		if pendingRec.Code != http.StatusOK {
			t.Fatalf("admin pending status = %d, want 200; body = %s", pendingRec.Code, pendingRec.Body.String())
		}
		pending := decodeJSON[handler.Page[handler.PendingIngredient]](t, pendingRec)
		if len(pending.Items) != 1 || pending.Items[0].ID != suggested.ID {
			t.Fatalf("pending items = %+v, want [%s]", pending.Items, suggested.ID)
		}
		if pending.Items[0].SuggestedBy == nil || *pending.Items[0].SuggestedBy != alice.ID ||
			pending.Items[0].SuggestedByUsername == nil || *pending.Items[0].SuggestedByUsername != alice.Username {
			t.Fatalf("suggester = (%v, %v), want (%s, %q)", pending.Items[0].SuggestedBy, pending.Items[0].SuggestedByUsername, alice.ID, alice.Username)
		}

		// Admin edits before approving, then approves
		edited := handler.IngredientRequest{Name: "Shelled Edamame", Protein: 12.0, Fat: 5.0, Carbohydrates: 9.0}
		if rec := doJSON(t, router, http.MethodPut, "/api/admin/ingredients/"+suggested.ID.String(), adminToken, edited); rec.Code != http.StatusOK {
			t.Fatalf("admin edit pending status = %d, want 200; body = %s", rec.Code, rec.Body.String())
		}
		approveRec := doJSON(t, router, http.MethodPatch, "/api/admin/ingredients/"+suggested.ID.String()+"/approve", adminToken, nil)
		if approveRec.Code != http.StatusOK {
			t.Fatalf("admin approve status = %d, want 200; body = %s", approveRec.Code, approveRec.Body.String())
		}
		approved := decodeJSON[handler.Ingredient](t, approveRec)
		if approved.Name != edited.Name || approved.Protein != edited.Protein {
			t.Fatalf("approved = %+v, want %+v", approved, edited)
		}

		// Approving again returns 404
		if rec := doJSON(t, router, http.MethodPatch, "/api/admin/ingredients/"+suggested.ID.String()+"/approve", adminToken, nil); rec.Code != http.StatusNotFound {
			t.Fatalf("re-approve status = %d, want 404", rec.Code)
		}

		// Now visible publicly and attachable to recipe, and gone from pending
		if rec := doJSON(t, router, http.MethodGet, "/api/ingredients/"+suggested.ID.String(), aliceToken, nil); rec.Code != http.StatusOK {
			t.Fatalf("get approved status = %d, want 200", rec.Code)
		}
		if rec := doJSON(t, router, http.MethodPost, "/api/recipes/"+aliceRecipe.ID.String()+"/ingredients", aliceToken,
			handler.RecipeIngredientCreateRequest{IngredientID: suggested.ID, Amount: 100}); rec.Code != http.StatusCreated {
			t.Fatalf("attach approved status = %d, want 201; body = %s", rec.Code, rec.Body.String())
		}
		pendingAfter := decodeJSON[handler.Page[handler.PendingIngredient]](t, doJSON(t, router, http.MethodGet, "/api/admin/ingredients/pending", adminToken, nil))
		if len(pendingAfter.Items) != 0 {
			t.Fatalf("pending after approve = %+v, want empty", pendingAfter.Items)
		}
	})

	t.Run("reject pending via delete", func(t *testing.T) {
		router := newTestRouter(t)

		rec := doJSON(t, router, http.MethodPost, "/api/ingredients/suggestions", aliceToken, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("suggest status = %d, want 201", rec.Code)
		}
		suggested := decodeJSON[handler.Ingredient](t, rec)

		if delRec := doJSON(t, router, http.MethodDelete, "/api/admin/ingredients/"+suggested.ID.String(), adminToken, nil); delRec.Code != http.StatusNoContent {
			t.Fatalf("reject status = %d, want 204", delRec.Code)
		}
		pending := decodeJSON[handler.Page[handler.PendingIngredient]](t, doJSON(t, router, http.MethodGet, "/api/admin/ingredients/pending", adminToken, nil))
		if len(pending.Items) != 0 {
			t.Fatalf("pending after reject = %+v, want empty", pending.Items)
		}
	})

	t.Run("duplicate name conflict", func(t *testing.T) {
		router := newTestRouter(t)

		rec := doJSON(t, router, http.MethodPost, "/api/ingredients/suggestions", aliceToken,
			handler.IngredientRequest{Name: chicken.Name, Protein: 30, Fat: 3, Carbohydrates: 0})
		if rec.Code != http.StatusConflict {
			t.Fatalf("duplicate status = %d, want 409; body = %s", rec.Code, rec.Body.String())
		}
		assertErrorJSON(t, rec)
	})

	t.Run("macros sum over 100 rejected", func(t *testing.T) {
		router := newTestRouter(t)

		rec := doJSON(t, router, http.MethodPost, "/api/ingredients/suggestions", aliceToken,
			handler.IngredientRequest{Name: "Impossible Food", Protein: 60, Fat: 30, Carbohydrates: 20})
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("invalid macros status = %d, want 400; body = %s", rec.Code, rec.Body.String())
		}
		assertErrorJSON(t, rec)
	})
}
