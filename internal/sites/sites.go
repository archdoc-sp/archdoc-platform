// Package sites keeps generated sites in object storage — SeaweedFS locally, any S3-compatible
// store elsewhere. A run's files live under one prefix, so a run that fails or turns out unchanged
// removes all of them at once.
package sites

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/cruzambrociogl/archdoc-platform/internal/config"
)

// RunPrefix is where a run's files are kept: its site and its model.json, and nothing else's.
func RunPrefix(id int64) string { return fmt.Sprintf("runs/%d/", id) }

// Store is a bucket of sites.
type Store struct {
	c      *minio.Client
	bucket string
}

// Open is the store S3_ENDPOINT and S3_BUCKET name. With no S3_ACCESS_KEY the requests are
// anonymous, as the development SeaweedFS takes them.
func Open() (*Store, error) {
	endpoint, err := config.Must("S3_ENDPOINT")
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("S3_ENDPOINT: %w", err)
	}
	c, err := minio.New(u.Host, &minio.Options{
		Creds:  credentials.NewStaticV4(config.Get("S3_ACCESS_KEY", ""), config.Get("S3_SECRET_KEY", ""), ""),
		Secure: u.Scheme == "https",
	})
	if err != nil {
		return nil, err
	}
	return &Store{c: c, bucket: config.Get("S3_BUCKET", "sites")}, nil
}

// Upload puts every file under dir at prefix, each with the type its extension names. It returns
// how many files it put and their size.
func (s *Store) Upload(ctx context.Context, dir, prefix string) (files int, size int64, err error) {
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		n, err := s.Put(ctx, p, path.Join(prefix, filepath.ToSlash(rel)))
		files, size = files+1, size+n
		return err
	})
	return files, size, err
}

// Put uploads one file at key.
func (s *Store) Put(ctx context.Context, file, key string) (int64, error) {
	f, err := os.Open(file)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return 0, err
	}
	_, err = s.c.PutObject(ctx, s.bucket, key, f, info.Size(), minio.PutObjectOptions{ContentType: contentType(key)})
	return info.Size(), err
}

// File is one file of a site, opened: its content, size, type, and the tag that changes when it does.
type File struct {
	Body io.ReadCloser
	Size int64
	Type string
	ETag string
}

// Get opens one file of a site. ErrNotFound when there is none.
func (s *Store) Get(ctx context.Context, key string) (File, error) {
	o, err := s.c.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return File{}, err
	}
	info, err := o.Stat()
	if err != nil {
		o.Close()
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			return File{}, ErrNotFound
		}
		return File{}, err
	}
	return File{Body: o, Size: info.Size, Type: contentType(key), ETag: info.ETag}, nil
}

// ErrNotFound is a file a site does not have.
var ErrNotFound = errors.New("no such file in the site")

// Remove deletes everything under prefix.
func (s *Store) Remove(ctx context.Context, prefix string) error {
	objects := s.c.ListObjects(ctx, s.bucket, minio.ListObjectsOptions{Prefix: prefix, Recursive: true})
	for e := range s.c.RemoveObjects(ctx, s.bucket, objects, minio.RemoveObjectsOptions{}) {
		if e.Err != nil {
			return e.Err
		}
	}
	return nil
}

// Count is how many objects are under prefix — for tests, and for checking nothing was left.
func (s *Store) Count(ctx context.Context, prefix string) (int, error) {
	n := 0
	for o := range s.c.ListObjects(ctx, s.bucket, minio.ListObjectsOptions{Prefix: prefix, Recursive: true}) {
		if o.Err != nil {
			return n, o.Err
		}
		n++
	}
	return n, nil
}

func contentType(key string) string {
	switch ext := strings.ToLower(path.Ext(key)); ext {
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".json":
		return "application/json"
	case ".md", ".mmd":
		return "text/plain; charset=utf-8"
	default:
		if t := mime.TypeByExtension(ext); t != "" {
			return t
		}
		return "application/octet-stream"
	}
}
