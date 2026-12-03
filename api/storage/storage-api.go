package storage

import (
	"context"
	"errors"
)

// Store reads and writes names relative to the data directory, including their
// extensions (for example, recipes/recipe_1.json or recipes-xml/soup.xml).
type Store interface {
	Get(context.Context, string) ([]byte, error)
	Put(context.Context, string, []byte) error
	Delete(context.Context, string) error
}

type storeContextKey struct{}

// WithStore injects a store for controllers and other request-scoped callers.
func WithStore(ctx context.Context, store Store) context.Context {
	return context.WithValue(ctx, storeContextKey{}, store)
}

func fromContext(ctx context.Context) (Store, error) {
	store, ok := ctx.Value(storeContextKey{}).(Store)
	if !ok || store == nil {
		return nil, errors.New("storage: no store configured in context")
	}
	return store, nil
}

// GetFile returns the bytes of the named JSON file.
func GetFile(file string, ctx context.Context) ([]byte, error) {
	store, err := fromContext(ctx)
	if err != nil {
		return nil, err
	}
	return store.Get(ctx, file+".json")
}

// PutFile writes the named JSON file.
func PutFile(file string, data []byte, ctx context.Context) error {
	store, err := fromContext(ctx)
	if err != nil {
		return err
	}
	return store.Put(ctx, file+".json", data)
}

// PutXMLFile writes the named XML file.
func PutXMLFile(file string, data []byte, ctx context.Context) error {
	store, err := fromContext(ctx)
	if err != nil {
		return err
	}
	return store.Put(ctx, file+".xml", data)
}

// RemoveFile removes the named JSON file.
func RemoveFile(file string, ctx context.Context) error {
	store, err := fromContext(ctx)
	if err != nil {
		return err
	}
	return store.Delete(ctx, file+".json")
}
