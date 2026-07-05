package store_client

import "context"

type Client interface {
	GetStoreByUserID(ctx context.Context, userID string) (string, error)
}