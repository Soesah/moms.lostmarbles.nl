package category

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/Soesah/moms.lostmarbles.nl/api/models"
	"github.com/Soesah/moms.lostmarbles.nl/api/storage"
)

func TestControllerWithFileStore(t *testing.T) {
	store := storage.NewFileStore(t.TempDir())
	ctx := storage.WithStore(context.Background(), store)
	r := httptest.NewRequest("GET", "/", nil).WithContext(ctx)
	controller := &Controller{}
	if err := controller.Store([]models.Category{{ID: 7, NameSingular: "Soup"}}, r); err != nil {
		t.Fatal(err)
	}
	loaded := &Controller{}
	categories, err := loaded.Load(r)
	if err != nil || len(categories) != 1 || categories[0].NameSingular != "Soup" {
		t.Fatalf("Load: %+v, %v", categories, err)
	}
	if got := loaded.GetNewID(); got != 8 {
		t.Fatalf("next ID = %d, want 8", got)
	}
	if err := store.Put(ctx, "categories.json", []byte("{")); err != nil {
		t.Fatal(err)
	}
	if _, err := loaded.Load(r); err == nil {
		t.Fatal("malformed JSON accepted")
	}
}

type failingStore struct {
	err error
}

func (s failingStore) Get(context.Context, string) ([]byte, error) { return nil, s.err }
func (s failingStore) Put(context.Context, string, []byte) error   { return s.err }
func (s failingStore) Delete(context.Context, string) error        { return s.err }

func TestControllerPropagatesStoreErrors(t *testing.T) {
	want := errors.New("storage unavailable")
	ctx := storage.WithStore(context.Background(), failingStore{err: want})
	r := httptest.NewRequest("GET", "/", nil).WithContext(ctx)
	controller := &Controller{}
	if _, err := controller.Load(r); !errors.Is(err, want) {
		t.Fatalf("Load error = %v, want %v", err, want)
	}
	if err := controller.Store([]models.Category{{ID: 1}}, r); !errors.Is(err, want) {
		t.Fatalf("Store error = %v, want %v", err, want)
	}
}
