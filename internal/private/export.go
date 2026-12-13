package private

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
	"github.com/cruzambrociogl/archdoc-platform/internal/seal"
	"github.com/cruzambrociogl/archdoc-platform/internal/vault"
)

// GET …/export → every version of the project, each its record and its site, opened, in one archive
// (platform-plan §8.7, decisions 18 Nov): for its Owners and Admins, and still during a deleted
// project's read-only month.
func (rd *Reader) export(w http.ResponseWriter, r *http.Request) {
	a, pr, repo, ok := rd.project(w, r)
	if !ok {
		return
	}
	if !a.Manages() {
		reply(w, http.StatusForbidden, map[string]string{"error": "Admins and Owners export a project."})
		return
	}
	ctx := r.Context()
	var versions []queries.ExportVersionsRow
	if repo != nil {
		var err error
		if versions, err = rd.Q.ExportVersions(ctx, repo.ID); err != nil {
			rd.fail(w, "export", err)
			return
		}
	}
	key, err := rd.Vault.Key(ctx, a.Org.ID)
	if err != nil {
		rd.fail(w, "key", err)
		return
	}
	// Built whole before anything is sent, so a failure is an error, not half an archive.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name string, b []byte, at time.Time) error {
		f, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: at})
		if err != nil {
			return err
		}
		_, err = f.Write(b)
		return err
	}
	now := time.Now()
	if rd.Now != nil {
		now = rd.Now()
	}
	readme := fmt.Sprintf("%s, exported from archdoc on %s.\n\n%d versions, oldest first. Each folder holds\n"+
		"  record.json  the record its CI sent: exactly what archdoc received\n"+
		"  site/        its documentation, as a site any static host serves\n", pr.Name, now.UTC().Format("2 January 2006"), len(versions))
	if err := add("README.txt", []byte(readme), now); err != nil {
		rd.fail(w, "export", err)
		return
	}
	for i, v := range versions {
		dir := fmt.Sprintf("version-%d/", i+1)
		at := now
		if v.FinishedAt != nil {
			at = *v.FinishedAt
		}
		rec, err := vault.OpenZipped(key, v.SealedRecord, vault.RecordOf(pr.ID))
		if err != nil {
			rd.fail(w, "export record", err)
			return
		}
		var pretty bytes.Buffer
		if json.Indent(&pretty, rec, "", "  ") == nil {
			rec = append(pretty.Bytes(), '\n')
		}
		if err := add(dir+"record.json", rec, at); err != nil {
			rd.fail(w, "export", err)
			return
		}
		if v.SiteKey == nil {
			continue
		}
		keys, err := rd.Bucket.List(ctx, *v.SiteKey)
		if err != nil {
			rd.fail(w, "export site", err)
			return
		}
		for _, k := range keys {
			sealed, err := rd.Bucket.GetBytes(ctx, k)
			if err != nil {
				rd.fail(w, "export site", err)
				return
			}
			b, err := seal.Open(key, sealed, vault.FileAt(k))
			if err != nil {
				rd.fail(w, "export open", err)
				return
			}
			if err := add(dir+"site/"+strings.TrimPrefix(k, *v.SiteKey), b, at); err != nil {
				rd.fail(w, "export", err)
				return
			}
		}
	}
	if err := zw.Close(); err != nil {
		rd.fail(w, "export", err)
		return
	}
	rd.Accounts.Audit(ctx, a, "projects", "exported every version of "+pr.Name, fmt.Sprintf("%d versions", len(versions)))
	h := w.Header()
	h.Set("Content-Type", "application/zip")
	h.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s-archdoc.zip"`, pr.Slug))
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	w.Write(buf.Bytes())
}
