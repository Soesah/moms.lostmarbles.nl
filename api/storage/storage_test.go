package storage

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	gcs "cloud.google.com/go/storage"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
)

func TestFileStoreJSONAndXML(t *testing.T) {
	dir := t.TempDir()
	for _, subdir := range []string{"recipes", "recipes-xml"} {
		if err := os.Mkdir(filepath.Join(dir, subdir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	store := NewFileStore(dir)
	ctx := WithStore(context.Background(), store)
	jsonData := []byte(`{"id":1}`)
	if err := PutFile("recipes/recipe_1", jsonData, ctx); err != nil {
		t.Fatal(err)
	}
	got, err := GetFile("recipes/recipe_1", ctx)
	if err != nil || string(got) != string(jsonData) {
		t.Fatalf("JSON read: %s, %v", got, err)
	}
	if err := PutXMLFile("recipes-xml/soup", []byte("<recipe/>"), ctx); err != nil {
		t.Fatal(err)
	}
	got, err = os.ReadFile(filepath.Join(dir, "recipes-xml/soup.xml"))
	if err != nil || string(got) != "<recipe/>" {
		t.Fatalf("XML file: %s, %v", got, err)
	}
	if err := RemoveFile("recipes/recipe_1", ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := GetFile("recipes/recipe_1", ctx); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("deleted file read: %v", err)
	}
	if err := RemoveFile("recipes/recipe_1", ctx); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing file delete: %v", err)
	}
	if err := PutFile("missing/file", nil, ctx); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing directory write: %v", err)
	}
}

func TestFileStoreCanceledContext(t *testing.T) {
	store := NewFileStore(t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := store.Get(ctx, "file.json"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Get: %v", err)
	}
	if err := store.Put(ctx, "file.json", nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("Put: %v", err)
	}
	if err := store.Delete(ctx, "file.json"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Delete: %v", err)
	}
}

func TestMissingStoreReturnsError(t *testing.T) {
	ctx := context.Background()
	if _, err := GetFile("file", ctx); err == nil {
		t.Fatal("GetFile accepted missing store")
	}
	for _, err := range []error{
		PutFile("file", nil, ctx),
		PutXMLFile("file", nil, ctx),
		RemoveFile("file", ctx),
	} {
		if err == nil {
			t.Fatal("write accepted missing store")
		}
	}
}

func TestGCSStoreReturnsUploadCloseError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":{"code":403,"message":"upload denied"}}`, http.StatusForbidden)
	}))
	defer server.Close()
	client, err := gcs.NewClient(context.Background(),
		option.WithEndpoint(server.URL),
		option.WithHTTPClient(server.Client()),
		option.WithoutAuthentication(),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	store := NewGCSStore(client, "test-bucket")
	err = store.Put(context.Background(), "recipes.json", []byte("[]"))
	var apiError *googleapi.Error
	if !errors.As(err, &apiError) || apiError.Code != http.StatusForbidden {
		t.Fatalf("upload finalization error = %v, want HTTP 403", err)
	}
}
