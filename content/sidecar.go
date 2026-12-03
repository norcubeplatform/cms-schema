package content

import (
	"crypto/sha1"
	"encoding/hex"
	"path"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// SidecarDir is where the CMS keeps block identities, mirroring the
// content tree: `src/content/pages/about.md` has its sidecar at
// `.norcube/cms/meta/src/content/pages/about.yml`.
const SidecarDir = ".norcube/cms/meta"

// Sidecar is one identity file: a page's (Page, Arrays, Translation), or a
// media file's (Media).
type Sidecar struct {
	SchemaVersion int                   `yaml:"schemaVersion"`
	Page          string                `yaml:"page,omitempty"`
	Arrays        map[string][]ItemMeta `yaml:"arrays,omitempty"`
	// Translation, on a language version, records that a person (or
	// Norcube AI, confirmed by one) checked it against its source and
	// found it current.
	Translation *TranslationMark `yaml:"translation,omitempty"`
	// Media, on a media file's sidecar (MediaSidecarPath), records where
	// the file came from: a stock photo's provider, id, author and
	// licence. It is the record a takedown or a credit is found from.
	Media *MediaSource `yaml:"media,omitempty"`
}

// MediaSource is where a media file came from.
type MediaSource struct {
	// Source is how the file entered the repository (MediaSourceStock).
	Source string `yaml:"source"`
	// Provider and ID name the photo in its library (schema.StockProvider
	// values; the id as the provider gives it).
	Provider string `yaml:"provider"`
	ID       string `yaml:"id"`
	// SourceURL is the photo's page at the provider.
	SourceURL string `yaml:"sourceUrl,omitempty"`
	Author    string `yaml:"author,omitempty"`
	AuthorURL string `yaml:"authorUrl,omitempty"`
	// License is a schema.StockLicense value; LicenseURL its text.
	License    string `yaml:"license"`
	LicenseURL string `yaml:"licenseUrl,omitempty"`
	// ImportedAt is when it was imported (RFC 3339, UTC); ImportedBy the
	// person's id, never a name or an address.
	ImportedAt string `yaml:"importedAt,omitempty"`
	ImportedBy string `yaml:"importedBy,omitempty"`
	// Original is the photo's size at the provider, before the CMS scaled
	// it down.
	Original *MediaSize `yaml:"original,omitempty"`
}

// MediaSize is an image's size in pixels.
type MediaSize struct {
	Width  int `yaml:"width"`
	Height int `yaml:"height"`
}

// MediaSourceStock is the Source of a stock photo.
const MediaSourceStock = "stock"

// MediaSidecarPath returns the sidecar path of a media file. Unlike a
// page's, it keeps the file's extension (`photo.jpg` has
// `.norcube/cms/meta/<dir>/photo.jpg.yml`), so a page and a media file of
// one name never share a sidecar.
func MediaSidecarPath(filePath string) string {
	cleaned := strings.Trim(strings.TrimSpace(filePath), "/")
	if cleaned == "" {
		return ""
	}
	return path.Join(SidecarDir, cleaned+".yml")
}

// MediaPathForSidecar returns the media file a sidecar would describe:
// the sidecar's path under SidecarDir without `.yml`, when that keeps an
// extension. False for a path outside SidecarDir or one without an
// extension (a page's sidecar).
func MediaPathForSidecar(sidecarPath string) (string, bool) {
	rel := strings.TrimPrefix(strings.Trim(sidecarPath, "/"), SidecarDir+"/")
	if rel == sidecarPath || rel == "" || !strings.HasSuffix(rel, ".yml") {
		return "", false
	}
	base := strings.TrimSuffix(rel, ".yml")
	if path.Ext(base) == "" {
		return "", false
	}
	return base, true
}

// MarshalSidecar writes a sidecar as the CMS commits it.
func MarshalSidecar(s Sidecar) ([]byte, error) {
	if s.SchemaVersion == 0 {
		s.SchemaVersion = 1
	}
	return yaml.Marshal(s)
}

// TranslationMark says that a language version was current with its
// source as of one version of each: the source's file was SourceBlob and
// this version's own file Blob. While this version's file is still Blob,
// quality.translation_outdated compares the source with SourceBlob
// instead of with the source as it was when this version last changed.
// Once this version's file changes, the mark no longer applies: its own
// change is the newer base.
type TranslationMark struct {
	// Source is the source version's path, from the repository root.
	Source string `yaml:"source"`
	// SourceBlob and Blob are git blob ids (BlobID).
	SourceBlob string `yaml:"sourceBlob"`
	Blob       string `yaml:"blob"`
}

// Applies reports whether the mark speaks for a version whose file is
// blob, against the source at source: both named and still the same.
func (m *TranslationMark) Applies(source, blob string) bool {
	return m != nil && m.Source != "" && m.Source == source && m.SourceBlob != "" && m.Blob != "" && m.Blob == blob
}

// BlobID is the git object id of a file with these bytes (SHA-1, as
// `git hash-object` gives it).
func BlobID(raw []byte) string {
	h := sha1.New()
	h.Write([]byte("blob " + strconv.Itoa(len(raw)) + "\x00"))
	h.Write(raw)
	return hex.EncodeToString(h.Sum(nil))
}

// ItemMeta is the identity of one array item.
type ItemMeta struct {
	ID     string                `yaml:"id"`
	Hashes []string              `yaml:"hashes,omitempty"`
	Arrays map[string][]ItemMeta `yaml:"arrays,omitempty"`
}

// SidecarPath returns the sidecar path of a content file.
func SidecarPath(contentPath string) string {
	cleaned := strings.Trim(strings.TrimSpace(contentPath), "/")
	if cleaned == "" {
		return ""
	}
	ext := path.Ext(cleaned)
	return path.Join(SidecarDir, strings.TrimSuffix(cleaned, ext)+".yml")
}

// ContentPathsForSidecar returns the files a sidecar could belong to: a
// content file per content extension, since a page's sidecar drops the
// extension, and the media file when the sidecar keeps one.
func ContentPathsForSidecar(sidecarPath string) []string {
	rel := strings.TrimPrefix(strings.Trim(sidecarPath, "/"), SidecarDir+"/")
	if rel == sidecarPath || rel == "" {
		return nil
	}
	base := strings.TrimSuffix(rel, ".yml")
	out := make([]string, 0, len(Extensions)+1)
	for _, ext := range Extensions {
		if ext == ".json" {
			continue
		}
		out = append(out, base+ext)
	}
	// A media file's sidecar keeps the file's extension.
	if media, ok := MediaPathForSidecar(sidecarPath); ok {
		out = append(out, media)
	}
	return out
}

// ParseSidecar reads a sidecar file.
func ParseSidecar(raw []byte) (Sidecar, error) {
	if len(strings.TrimSpace(string(raw))) == 0 {
		return Sidecar{SchemaVersion: 1}, nil
	}
	var out Sidecar
	if err := yaml.Unmarshal(raw, &out); err != nil {
		return Sidecar{}, err
	}
	if out.SchemaVersion == 0 {
		out.SchemaVersion = 1
	}
	return out, nil
}
