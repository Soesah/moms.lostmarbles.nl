package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Soesah/moms.lostmarbles.nl/api/auth"
	"github.com/Soesah/moms.lostmarbles.nl/api/models"
	"github.com/Soesah/moms.lostmarbles.nl/api/recipe"
	"github.com/Soesah/moms.lostmarbles.nl/api/storage"
	"github.com/Soesah/moms.lostmarbles.nl/api/user"
	"github.com/Soesah/moms.lostmarbles.nl/server/config"
	"golang.org/x/crypto/bcrypt"
)

func setupData(t *testing.T, data models.AuthData) {
	t.Helper()
	t.Chdir(t.TempDir())
	t.Setenv("ENVIRONMENT", "")
	config.Init()
	if err := os.Mkdir("data", 0700); err != nil {
		t.Fatal(err)
	}
	writeData(t, "users", data)
}

func writeData(t *testing.T, name string, value any) {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("data", name+".json"), data, 0600); err != nil {
		t.Fatal(err)
	}
}

func request(method, path, cookie string) *http.Request {
	r := httptest.NewRequest(method, path, nil)
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: auth.CookieKey, Value: cookie})
	}
	return r.WithContext(storage.WithStore(r.Context(), storage.NewFileStore("data")))
}

func TestLoginUpgradesOnlySessionUser(t *testing.T) {
	setupData(t, models.AuthData{
		Users: []models.User{
			{ID: 1, Name: "Chef", Password: "shared", UserLevel: models.ChefLevel},
			{ID: 2, Name: "Admin", Password: "shared", UserLevel: models.AdminLevel},
		},
	})
	r := request("GET", "/", "")
	session, _, err := auth.LoginCook("Chef", r)
	if err != nil {
		t.Fatal(err)
	}
	r = request("GET", "/", session.UUID)
	if _, _, err := auth.LoginChefOrAdmin("wrong", r); err == nil {
		t.Fatal("wrong password accepted")
	}
	session, loggedIn, err := auth.LoginChefOrAdmin("shared", r)
	if err != nil || loggedIn.AuthorizedLevel != models.ChefLevel {
		t.Fatalf("chef login: session=%+v auth=%+v err=%v", session, loggedIn, err)
	}
	data, err := (&auth.Controller{}).Load(r)
	if err != nil {
		t.Fatal(err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(data.Users[0].Password), []byte("shared")); err != nil {
		t.Fatalf("legacy password not upgraded: %v", err)
	}
	if data.Users[1].Password != "shared" {
		t.Fatal("unrelated user's password changed")
	}
	if _, _, err := auth.LoginChefOrAdmin("shared", r); err != nil {
		t.Fatalf("bcrypt login failed: %v", err)
	}
	created, err := user.CreateUser(models.User{Name: "New", Password: "secret"}, r)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(created.Password), []byte("secret")) != nil {
		t.Fatalf("new password not hashed: %v", err)
	}
}

func TestSessionErrorsAndExpiry(t *testing.T) {
	setupData(t, models.AuthData{
		Users:    []models.User{{ID: 1, Name: "A"}},
		Sessions: []models.Session{{UUID: "expired", UserID: 1, Expires: time.Now().Add(-time.Hour)}},
	})
	if _, err := auth.GetSession(request("GET", "/", "expired")); err == nil {
		t.Fatal("expired session accepted")
	}
	if err := os.WriteFile("data/users.json", []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.GetSession(request("GET", "/", "expired")); err == nil || strings.Contains(err.Error(), "Session not found") {
		t.Fatalf("load error not propagated: %v", err)
	}
}

func TestRouteAuthorizationAndDeletes(t *testing.T) {
	setupData(t, models.AuthData{
		Users: []models.User{{ID: 1, Name: "Admin", UserLevel: models.AdminLevel}},
		Sessions: []models.Session{
			{UUID: "cook", UserID: 1, UserLevel: models.AdminLevel, AuthorizedLevel: models.CookLevel, Expires: time.Now().Add(time.Hour)},
			{UUID: "chef", UserID: 1, UserLevel: models.ChefLevel, AuthorizedLevel: models.ChefLevel, Expires: time.Now().Add(time.Hour)},
			{UUID: "admin", UserID: 1, UserLevel: models.AdminLevel, AuthorizedLevel: models.AdminLevel, Expires: time.Now().Add(time.Hour)},
		},
	})
	router := newRouter(storage.NewFileStore("data"))
	for _, tc := range []struct {
		method, path, cookie string
		want                 int
	}{
		{"GET", "/api/recipe/convert", "", 401},
		{"GET", "/api/recipe/convert", "cook", 401},
		{"GET", "/api/recipe/convert", "chef", 401},
		{"GET", "/api/menu/analyze", "", 401},
		{"GET", "/api/menu/update", "chef", 401},
		{"GET", "/api/auth/clear-stale-sessions", "cook", 401},
		{"POST", "/api/menu", "cook", 401},
		{"DELETE", "/api/menu/42", "", 401},
		{"DELETE", "/api/menu/meal/42", "", 401},
		{"DELETE", "/api/menu/42", "chef", 500},
		{"DELETE", "/api/menu/meal/42", "chef", 500},
		{"GET", "/api/auth/clear-stale-sessions", "admin", 200},
	} {
		t.Run(tc.method+" "+tc.path+" "+tc.cookie, func(t *testing.T) {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, request(tc.method, tc.path, tc.cookie))
			if w.Code != tc.want {
				t.Fatalf("status = %d, want %d", w.Code, tc.want)
			}
		})
	}
}

func TestNewRecipesShortLists(t *testing.T) {
	setupData(t, models.AuthData{})
	for _, n := range []int{0, 1, 3} {
		list := make([]models.RecipeItem, n)
		for i := range list {
			list[i].ID = int64(i + 1)
			list[i].CreationDate = time.Now().Add(time.Duration(i) * time.Hour)
		}
		writeData(t, "recipes", list)
		got, err := recipe.GetNewRecipes(request("GET", "/", ""))
		if err != nil {
			t.Fatal(err)
		}
		want := n
		if want > 2 {
			want = 2
		}
		if len(got) != want || (n > 0 && got[0].ID != int64(n)) {
			t.Fatalf("n=%d: got %+v", n, got)
		}
	}
}

func TestConvertRecipesReturnsWriteError(t *testing.T) {
	setupData(t, models.AuthData{})
	writeData(t, "recipes", []models.RecipeItem{{ID: 1}})
	if err := os.Mkdir("data/recipes", 0700); err != nil {
		t.Fatal(err)
	}
	writeData(t, "recipes/recipe_1", models.Recipe{ID: 1, Slug: "missing-output-directory"})
	if err := recipe.ConvertRecipes(request("GET", "/", "")); err == nil {
		t.Fatal("expected XML write error")
	}
}

func TestLoginCookieAndUserRedaction(t *testing.T) {
	setupData(t, models.AuthData{Users: []models.User{{ID: 1, Name: "Chef", Password: "legacy", UserLevel: models.ChefLevel}}})
	router := newRouter(storage.NewFileStore("data"))
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/api/auth/login/cook", bytes.NewBufferString(`{"name":"Chef"}`))
	router.ServeHTTP(w, r)
	if w.Code != 200 || len(w.Result().Cookies()) != 1 {
		t.Fatalf("login: status %d cookies %v", w.Code, w.Result().Cookies())
	}
	cookie := w.Result().Cookies()[0]
	if cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("dev cookie flags: %+v", cookie)
	}
	w = httptest.NewRecorder()
	router.ServeHTTP(w, request("GET", "/api/user", cookie.Value))
	if w.Code != 200 || strings.Contains(w.Body.String(), "legacy") || strings.Contains(w.Body.String(), `"pass"`) {
		t.Fatalf("user response: %s", w.Body.String())
	}
}
