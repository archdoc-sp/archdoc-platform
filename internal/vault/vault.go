// Package vault keeps a private project's output sealed (platform-plan §8.7): its record, its
// explanation and every file of its site, each sealed with its organisation's data key — itself sealed
// by the master key — and bound to what it is, so nothing sealed for one project or one file opens as
// another. The API seals what a publish sends; the worker opens it to build, and seals what it builds.
package vault

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
	"github.com/cruzambrociogl/archdoc-platform/internal/seal"
)

// Vault holds the master key.
type Vault struct {
	Master seal.Key
	Q      *queries.Queries
}

// Key is an organisation's data key, made — and sealed into its row — the first time one is needed.
// Two publishes making it at once agree: only the first is kept, and both read it back.
func (v *Vault) Key(ctx context.Context, org int64) (seal.Key, error) {
	sealed, err := v.Q.OrganisationKey(ctx, org)
	if err != nil {
		return seal.Key{}, err
	}
	if sealed == nil {
		k, err := seal.NewKey()
		if err != nil {
			return seal.Key{}, err
		}
		b, err := seal.SealKey(v.Master, k, org)
		if err != nil {
			return seal.Key{}, err
		}
		if _, err := v.Q.SetOrganisationKey(ctx, queries.SetOrganisationKeyParams{ID: org, DataKey: b}); err != nil {
			return seal.Key{}, err
		}
		if sealed, err = v.Q.OrganisationKey(ctx, org); err != nil {
			return seal.Key{}, err
		}
	}
	return seal.OpenKey(v.Master, sealed, org)
}

// Opened is a key already opened, from Key or from a sealed key the caller read with its row.
func (v *Vault) Opened(org int64, sealed []byte) (seal.Key, error) {
	if sealed == nil {
		return seal.Key{}, errors.New("the organisation has no key yet")
	}
	return seal.OpenKey(v.Master, sealed, org)
}

// What each sealed thing is bound to: its project, and for a site's file, its key in the bucket.
func RecordOf(project int64) []byte { return fmt.Appendf(nil, "record of project %d", project) }
func InterpretationOf(project int64) []byte {
	return fmt.Appendf(nil, "interpretation of project %d", project)
}
func FileAt(key string) []byte { return []byte("file " + key) }

// MemoryOf is a private project's AI memory: what its descriptions and parts were answered before.
func MemoryOf(project int64) []byte { return fmt.Appendf(nil, "ai memory of project %d", project) }

// SealZipped compresses b, then seals it: records and explanations are text, and small zipped.
func SealZipped(k seal.Key, b, what []byte) ([]byte, error) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(b); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return seal.Seal(k, buf.Bytes(), what)
}

// OpenZipped opens what SealZipped made.
func OpenZipped(k seal.Key, sealed, what []byte) ([]byte, error) {
	z, err := seal.Open(k, sealed, what)
	if err != nil {
		return nil, err
	}
	zr, err := gzip.NewReader(bytes.NewReader(z))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(zr)
}

// MasterFromEnv is the master key, MASTER_KEY: 32 bytes in base64. The API and the worker refuse to
// start without it — private output is never kept unsealed.
func MasterFromEnv(get func(name string) (string, error)) (seal.Key, error) {
	s, err := get("MASTER_KEY")
	if err != nil {
		return seal.Key{}, err
	}
	k, err := seal.ParseKey(s)
	if err != nil {
		return seal.Key{}, fmt.Errorf("MASTER_KEY: %w", err)
	}
	return k, nil
}
