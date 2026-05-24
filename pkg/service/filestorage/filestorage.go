package filestorage

import (
	"context"
	"io"

	"gocloud.dev/blob"
)

type Filestorage interface {
	GetBucketName() string
	Upload(ctx context.Context, key string, r io.Reader, opts *blob.WriterOptions) error
	Download(ctx context.Context, key string, w io.Writer, opts *blob.ReaderOptions) error
	ListPage(ctx context.Context, pageToken []byte, pageSize int, opts *blob.ListOptions) (retval []*blob.ListObject, nextPageToken []byte, err error)
	Exists(ctx context.Context, key string) (bool, error)
	IsAccessible(ctx context.Context) (bool, error)
	Delete(ctx context.Context, key string) (err error)
	SignedURL(ctx context.Context, key string, opts *blob.SignedURLOptions) (string, error)
	Close() error
	Copy(ctx context.Context, dstKey, srcKey string, opts *blob.CopyOptions) (err error)
}

type FilestorageModule struct {
	*blob.Bucket
	BucketName string
}

func NewFilestorage(bucket *blob.Bucket, bucketName string) Filestorage {
	return &FilestorageModule{
		Bucket:     bucket,
		BucketName: bucketName,
	}
}

func (m *FilestorageModule) GetBucketName() string {
	return m.BucketName
}
