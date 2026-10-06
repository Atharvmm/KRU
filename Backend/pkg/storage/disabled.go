package storage

import "context"

// Disabled refuses uploads. Production uses this until R2 is configured so
// files are never written to the API disk.
type Disabled struct{}

func (Disabled) PresignPut(context.Context, string, uint64, string, int64) (UploadIntent, error) {
	return UploadIntent{}, ErrNotConfigured
}

func (Disabled) Confirm(context.Context, string, uint64, string) (string, error) {
	return "", ErrNotConfigured
}

func (Disabled) DeleteStored(context.Context, string, string) error { return nil }

func (Disabled) PresignGet(context.Context, string) (string, error) {
	return "", ErrNotConfigured
}
