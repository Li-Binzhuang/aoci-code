// Package assetroot resolves where a repository's AOCI formal assets live.
//
// AOCI's assets (aoci.txt, aoci.meta.txt, aoci.code.txt and the .aoci runtime
// directory) normally sit in the repository they describe. A single person who
// indexes many production repositories does not want those files in the source
// trees at all: they would show up as untracked content and a cleanup would
// destroy the index.
//
// This package is the single indirection for that layout. Root maps a source
// repository root to the directory that holds its formal assets, so every path
// helper keeps taking the source root while the bytes land elsewhere. The
// mapping is machine-level (never committed to any repository) and lives in
// $AOCI_INDEX_ROOTS_FILE, or $XDG_CONFIG_HOME/aoci/index-roots.json, or
// ~/.config/aoci/index-roots.json.
//
// Absence of a mapping is the legacy layout: assets live in the source root.
package assetroot

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// EnvRootsFile names the machine roots file. It exists for tests and for hosts
// that keep personal configuration outside the XDG directories.
const EnvRootsFile = "AOCI_INDEX_ROOTS_FILE"

// RootsFileVersion is the on-disk schema version of the machine roots file.
const RootsFileVersion = 1

// rootsFile is the machine-level mapping from a source repository root to the
// directory that holds its formal cognition assets.
type rootsFile struct {
	Version  int               `json:"version"`
	Projects map[string]string `json:"projects"`
}

// cacheKey identifies one read of the machine roots file. A changed path,
// modification time, or size invalidates the parsed copy.
type cacheKey struct {
	path  string
	mtime int64
	size  int64
}

var (
	cacheMu   sync.RWMutex
	cacheKeyV cacheKey
	cacheVal  map[string]string
	cacheOK   bool
)

// FilePath returns the machine roots file path.
func FilePath() string {
	if custom := strings.TrimSpace(os.Getenv(EnvRootsFile)); custom != "" {
		return custom
	}
	if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" {
		return filepath.Join(xdg, "aoci", "index-roots.json")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".config", "aoci", "index-roots.json")
	}
	return filepath.Join(home, ".config", "aoci", "index-roots.json")
}

// Root returns the directory that holds the formal assets of sourceRoot.
//
// An unmapped repository keeps the legacy layout and returns its own root, so
// every caller can switch on identity (Root(root) == root) to know whether
// assets are external.
func Root(sourceRoot string) string {
	abs := absPath(sourceRoot)
	if mapped, ok := Lookup(abs); ok {
		return mapped
	}
	return abs
}

// Lookup reports the machine-level index root recorded for sourceRoot.
func Lookup(sourceRoot string) (string, bool) {
	abs := absPath(sourceRoot)
	projects, err := load()
	if err != nil {
		return "", false
	}
	if mapped, ok := projects[abs]; ok && strings.TrimSpace(mapped) != "" {
		return absPath(mapped), true
	}
	targetCanonical := canonical(sourceRoot)
	for source, mapped := range projects {
		if strings.TrimSpace(mapped) == "" {
			continue
		}
		if canonical(source) == targetCanonical {
			return absPath(mapped), true
		}
	}
	return "", false
}

// formalAssetNames are the Root and Volume files AOCI itself writes. They are
// the paths governance guards and recovery receipts name.
var formalAssetNames = map[string]bool{
	"aoci.txt":          true,
	"aoci.meta.txt":     true,
	"aoci.code.txt":     true,
	"aoci.database.txt": true,
}

// SourceOrAsset resolves rel against the asset root when it names a formal
// cognition asset and against the source root otherwise. Baseline files,
// recovery receipts and write guards all carry both kinds of path, so the
// decision belongs in one place.
func SourceOrAsset(sourceRoot, rel string) string {
	clean := filepath.ToSlash(rel)
	if formalAssetNames[clean] || clean == ".aoci" || strings.HasPrefix(clean, ".aoci/") {
		return filepath.Join(Root(sourceRoot), filepath.FromSlash(rel))
	}
	return filepath.Join(sourceRoot, filepath.FromSlash(rel))
}

// External reports whether sourceRoot's assets live outside the repository.
func External(sourceRoot string) bool {
	return Root(sourceRoot) != absPath(sourceRoot)
}

// Projects returns every mapping, sorted by source root. It is used by the
// "aoci index root list" command and by diagnostics.
func Projects() (map[string]string, error) {
	projects, err := load()
	if err != nil {
		return nil, err
	}
	copied := make(map[string]string, len(projects))
	for source, index := range projects {
		copied[source] = index
	}
	return copied, nil
}

// Set records or replaces the index root of sourceRoot.
func Set(sourceRoot, indexRoot string) error {
	absSource := absPath(sourceRoot)
	absIndex := absPath(indexRoot)
	if absSource == absIndex {
		return errors.New("索引根不能与源仓库相同: 传 --index-root 之外的目录, 或用 index root unset 恢复仓库内布局")
	}
	projects, err := load()
	if err != nil {
		return err
	}
	merged := make(map[string]string, len(projects)+1)
	for source, index := range projects {
		merged[source] = index
	}
	merged[absSource] = absIndex
	return save(merged)
}

// Unset removes the mapping of sourceRoot, restoring the in-repository layout.
func Unset(sourceRoot string) error {
	absSource := absPath(sourceRoot)
	projects, err := load()
	if err != nil {
		return err
	}
	if _, ok := projects[absSource]; !ok {
		return fmt.Errorf("没有找到 %s 的索引根映射", absSource)
	}
	merged := make(map[string]string, len(projects))
	for source, index := range projects {
		if source == absSource {
			continue
		}
		merged[source] = index
	}
	return save(merged)
}

// load returns the parsed mapping, cached until the file changes.
func load() (map[string]string, error) {
	path := FilePath()
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			store(path, 0, 0, map[string]string{}, false)
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf("读取索引根映射失败: %w", err)
	}
	key := cacheKey{path: path, mtime: info.ModTime().UnixNano(), size: info.Size()}
	cacheMu.RLock()
	if cacheOK && cacheKeyV == key {
		cached := cacheVal
		cacheMu.RUnlock()
		return cached, nil
	}
	cacheMu.RUnlock()

	raw, readErr := os.ReadFile(path)
	if readErr != nil {
		return nil, fmt.Errorf("读取索引根映射失败: %w", readErr)
	}
	var document rootsFile
	if err := json.Unmarshal(raw, &document); err != nil {
		return nil, fmt.Errorf("解析索引根映射失败 %s: %w", path, err)
	}
	if document.Version != 0 && document.Version != RootsFileVersion {
		return nil, fmt.Errorf("索引根映射版本不支持: %d (支持 %d)", document.Version, RootsFileVersion)
	}
	projects := make(map[string]string, len(document.Projects))
	for source, index := range document.Projects {
		if strings.TrimSpace(source) == "" || strings.TrimSpace(index) == "" {
			continue
		}
		projects[absPath(source)] = absPath(index)
	}
	store(path, key.mtime, key.size, projects, true)
	return projects, nil
}

func store(path string, mtime, size int64, projects map[string]string, ok bool) {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	cacheKeyV = cacheKey{path: path, mtime: mtime, size: size}
	cacheVal = projects
	cacheOK = ok
}

// save writes the mapping atomically, sorted for a stable diff.
func save(projects map[string]string) error {
	path := FilePath()
	document := rootsFile{Version: RootsFileVersion, Projects: map[string]string{}}
	sources := make([]string, 0, len(projects))
	for source := range projects {
		sources = append(sources, source)
	}
	sort.Strings(sources)
	for _, source := range sources {
		document.Projects[source] = projects[source]
	}
	raw, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("创建索引根映射目录失败: %w", err)
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".index-roots-*.tmp")
	if err != nil {
		return fmt.Errorf("写入索引根映射失败: %w", err)
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	if _, err := temp.Write(raw); err != nil {
		temp.Close()
		return fmt.Errorf("写入索引根映射失败: %w", err)
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return fmt.Errorf("写入索引根映射失败: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("写入索引根映射失败: %w", err)
	}
	if err := os.Chmod(tempName, 0o644); err != nil {
		return fmt.Errorf("写入索引根映射失败: %w", err)
	}
	if err := os.Rename(tempName, path); err != nil {
		return fmt.Errorf("写入索引根映射失败: %w", err)
	}
	store("", 0, 0, nil, false)
	return nil
}

// absPath makes a path absolute and clean without resolving symlinks.
//
// Resolution is deliberately avoided: AOCI's write guards reason about the
// directory the caller named, and a /var -> /private/var rewrite would make the
// index root look like an unsafe parent of itself. Lookup tolerates a mapping
// recorded under either form.
func absPath(path string) string {
	if path == "" {
		return ""
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}
	return filepath.Clean(abs)
}

// canonical resolves symlinks for mapping comparison only.
func canonical(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return absPath(path)
}
