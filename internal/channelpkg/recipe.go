package channelpkg

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/wadpatch"
)

// RecipePattern restricts recipe IDs used as storage directory names and in
// content URLs. Recipe IDs are server-controlled, but validating them here
// keeps path traversal and ambiguous URLs impossible.
var RecipePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,127}$`)

// RecipeDir returns the private package slot for a recipe. Recipes with the
// same title ID (for example YouTube USA/PAL or Wii Room languages) each keep
// their own complete package, so one build can never replace another.
func RecipeDir(root, recipeID string) (string, error) {
	if !RecipePattern.MatchString(recipeID) {
		return "", errors.New("invalid recipe ID")
	}
	return filepath.Join(root, "recipes", recipeID), nil
}

// LoadRecipe loads a recipe's package from its own slot and verifies the
// manifest belongs to that recipe.
func LoadRecipe(root, recipeID string) (Manifest, error) {
	var m Manifest
	if !RecipePattern.MatchString(recipeID) {
		return m, errors.New("invalid recipe ID")
	}
	dir := filepath.Join(root, "recipes", recipeID)
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return m, err
	}
	if err = json.Unmarshal(b, &m); err != nil {
		return m, err
	}
	if m.Recipe != recipeID {
		return m, errors.New("manifest recipe mismatch")
	}
	if !Installable(m.TitleID) || strings.ToLower(m.TitleID) != m.TitleID {
		return m, errors.New("invalid recipe title ID")
	}
	return m, nil
}

// FindByTitle returns the stored package for a title: the default package if
// present, otherwise any recipe package for that title ID. It is used where
// only metadata such as the installed version is needed.
func FindByTitle(root, title string) (Manifest, error) {
	title = strings.ToLower(title)
	if m, err := Load(root, title); err == nil {
		return m, nil
	}
	entries, err := os.ReadDir(filepath.Join(root, "recipes"))
	if err != nil {
		return Manifest{}, err
	}
	for _, entry := range entries {
		if !entry.IsDir() || !RecipePattern.MatchString(entry.Name()) {
			continue
		}
		m, err := LoadRecipe(root, entry.Name())
		if err == nil && strings.EqualFold(m.TitleID, title) {
			return m, nil
		}
	}
	return Manifest{}, os.ErrNotExist
}

// PackageDir is the on-disk directory holding a package's manifest and files.
func PackageDir(root string, m Manifest) (string, error) {
	if m.Recipe != "" {
		return RecipeDir(root, m.Recipe)
	}
	title := strings.ToLower(m.TitleID)
	if !Installable(title) {
		return "", errors.New("invalid title ID")
	}
	return filepath.Join(root, title), nil
}

// PublishRecipe validates and atomically publishes a patched retail title.
// The manifest's recipe marker prevents an old stock WAD cache from being
// mistaken for this patched release.
func PublishRecipe(title *wadpatch.Title, root, expectedTitle, recipeID string) (Manifest, error) {
	var m Manifest
	expectedTitle = strings.ToLower(expectedTitle)
	if title == nil || recipeID == "" {
		return m, errors.New("title and recipe ID are required")
	}
	if !RecipePattern.MatchString(recipeID) {
		return m, errors.New("invalid recipe ID")
	}
	if !Installable(expectedTitle) || title.TMD.TitleIDHex() != expectedTitle || title.Ticket.TitleIDHex() != expectedTitle {
		return m, errors.New("patched title ID does not match the catalog")
	}
	if title.TMD.TitleID != title.Ticket.TitleID {
		return m, errors.New("ticket and TMD title IDs differ")
	}
	if len(title.TMD.Records) == 0 || len(title.TMD.Records) != len(title.Contents) {
		return m, errors.New("inconsistent patched content table")
	}
	if !title.TMD.IsFakesigned() {
		return m, errors.New("patched title TMD is not fakesigned")
	}
	ids := make(map[uint32]bool, len(title.TMD.Records))
	indices := make(map[uint16]bool, len(title.TMD.Records))
	bootFound := false
	for i, record := range title.TMD.Records {
		if ids[record.ID] || indices[record.Index] {
			return m, errors.New("duplicate content ID or index")
		}
		ids[record.ID] = true
		indices[record.Index] = true
		bootFound = bootFound || record.Index == title.TMD.BootIndex
		plain, err := title.ContentPlain(i)
		if err != nil {
			return m, fmt.Errorf("validate patched content %08x: %w", record.ID, err)
		}
		if uint64(len(plain)) != record.Size {
			return m, fmt.Errorf("patched content %08x size does not match its TMD", record.ID)
		}
		m.Contents = append(m.Contents, fmt.Sprintf("%08x", record.ID))
	}
	if !bootFound {
		return m, errors.New("patched title is missing its boot content")
	}
	if len(title.CertChain) == 0 {
		return m, errors.New("patched title has no certificate chain")
	}
	m.TitleID = expectedTitle
	m.Version = title.TMD.TitleVersion
	m.Kind = "channel"
	m.Recipe = recipeID
	m.Source = title.SourceURL

	recipeRoot := filepath.Join(root, "recipes")
	if err := os.MkdirAll(recipeRoot, 0755); err != nil {
		return m, err
	}
	stage, err := os.MkdirTemp(recipeRoot, ".recipe-")
	if err != nil {
		return m, err
	}
	defer os.RemoveAll(stage)
	write := func(name string, data []byte, mode os.FileMode) error {
		return os.WriteFile(filepath.Join(stage, name), data, mode)
	}
	tmd := append(title.TMD.Dump(), title.CertChain...)
	if err := write("tmd", tmd, 0644); err != nil {
		return m, err
	}
	if err := write(fmt.Sprintf("tmd.%d", m.Version), tmd, 0644); err != nil {
		return m, err
	}
	if err := write("ticket.bin", title.Ticket.Dump(), 0600); err != nil {
		return m, err
	}
	if err := write("certs.bin", title.CertChain, 0600); err != nil {
		return m, err
	}
	for i, record := range title.TMD.Records {
		encSize := (record.Size + 15) &^ uint64(15)
		if uint64(len(title.Contents[i])) != encSize {
			return m, fmt.Errorf("encrypted content %08x is truncated", record.ID)
		}
		if err := write(m.Contents[i], title.Contents[i], 0644); err != nil {
			return m, err
		}
	}
	manifest, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return m, err
	}
	if err := write("manifest.json", manifest, 0644); err != nil {
		return m, err
	}
	if err := os.Chmod(stage, 0755); err != nil {
		return m, err
	}
	if err := replacePublishedPackage(recipeRoot, stage, recipeID); err != nil {
		return m, err
	}
	return m, nil
}

func replacePublishedPackage(root, stage, title string) error {
	dest := filepath.Join(root, title)
	old, err := os.MkdirTemp(root, ".old-")
	if err != nil {
		return err
	}
	if err := os.Remove(old); err != nil {
		return err
	}
	hadOld := true
	if err := os.Rename(dest, old); err != nil {
		if !os.IsNotExist(err) {
			return err
		}
		hadOld = false
	}
	if err := os.Rename(stage, dest); err != nil {
		if hadOld {
			_ = os.Rename(old, dest)
		}
		return err
	}
	if hadOld {
		_ = os.RemoveAll(old)
	}
	return nil
}
