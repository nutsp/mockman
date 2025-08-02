package config

import (
	"io/ioutil"
	"log/slog"
	"path/filepath"
	"strings"

	"mockman/internal/models"

	"gopkg.in/yaml.v3"
)

// Loader handles loading mock configurations from YAML files
type Loader struct {
	logger *slog.Logger
}

// NewLoader creates a new configuration loader
func NewLoader(logger *slog.Logger) *Loader {
	return &Loader{
		logger: logger,
	}
}

// LoadMocksFromDirectory loads all mock configurations from a directory
func (l *Loader) LoadMocksFromDirectory(dirPath string) ([]models.Mock, error) {
	var allMocks []models.Mock

	// Find all YAML files in the directory
	mockFiles, err := filepath.Glob(filepath.Join(dirPath, "*.yaml"))
	if err != nil {
		return nil, err
	}

	l.logger.Info("Found mock configuration files", "count", len(mockFiles), "directory", dirPath)

	// Load mocks from each file
	for _, file := range mockFiles {
		mocks, err := l.loadMocksFromFile(file)
		if err != nil {
			l.logger.Error("Error loading mocks from file", "file", file, "error", err)
			continue
		}
		allMocks = append(allMocks, mocks...)
	}

	l.logger.Info("Successfully loaded mock configurations", "total_mocks", len(allMocks))
	return allMocks, nil
}

// LoadMocksFromVersionedDirectory loads mock configurations with versioning support
func (l *Loader) LoadMocksFromVersionedDirectory(baseDir string) ([]models.Mock, error) {
	var allMocks []models.Mock

	// Find all version directories (v1, v2, etc.)
	versionDirs, err := filepath.Glob(filepath.Join(baseDir, "v*"))
	if err != nil {
		return nil, err
	}

	l.logger.Info("Found version directories", "count", len(versionDirs), "base_directory", baseDir, "directories", versionDirs)

	// Load mocks from each version directory
	for _, versionDir := range versionDirs {
		version := filepath.Base(versionDir)
		mocks, err := l.loadMocksFromVersionDirectory(versionDir, version)
		if err != nil {
			l.logger.Error("Error loading mocks from version directory", "version_dir", versionDir, "error", err)
			continue
		}
		allMocks = append(allMocks, mocks...)
	}

	l.logger.Info("Successfully loaded versioned mock configurations", "total_mocks", len(allMocks))
	return allMocks, nil
}

// loadMocksFromFile loads mock configurations from a single YAML file
func (l *Loader) loadMocksFromFile(filePath string) ([]models.Mock, error) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var raw models.MockFile
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	// Extract prefix from filename (e.g., "auth.yaml" -> "/auth")
	prefix := l.extractPrefixFromFilename(filePath)

	var all []models.Mock
	for _, mocks := range raw {
		// Apply prefix to all paths in this file
		for i := range mocks {
			mocks[i].Request.Path = prefix + mocks[i].Request.Path
		}
		all = append(all, mocks...)
	}

	l.logger.Debug("Loaded mocks from file", "file", filePath, "prefix", prefix, "count", len(all))
	return all, nil
}

// loadMocksFromVersionDirectory loads mocks from a specific version directory
func (l *Loader) loadMocksFromVersionDirectory(versionDir, version string) ([]models.Mock, error) {
	var allMocks []models.Mock

	// Find all YAML files in the version directory
	mockFiles, err := filepath.Glob(filepath.Join(versionDir, "*.yaml"))
	if err != nil {
		return nil, err
	}

	l.logger.Debug("Found mock files in version directory", "version", version, "count", len(mockFiles))

	// Load mocks from each file in this version
	for _, file := range mockFiles {
		mocks, err := l.loadMocksFromVersionedFile(file, version)
		if err != nil {
			l.logger.Error("Error loading mocks from versioned file", "file", file, "version", version, "error", err)
			continue
		}
		allMocks = append(allMocks, mocks...)
	}

	return allMocks, nil
}

// loadMocksFromVersionedFile loads mock configurations from a file with version prefix
func (l *Loader) loadMocksFromVersionedFile(filePath, version string) ([]models.Mock, error) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var raw models.MockFile
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	// Extract prefix from filename and add version
	prefix := l.extractPrefixFromFilename(filePath)
	versionedPrefix := "/" + version + prefix

	var all []models.Mock
	for _, mocks := range raw {
		// Apply versioned prefix to all paths in this file
		for i := range mocks {
			originalPath := mocks[i].Request.Path
			mocks[i].Request.Path = versionedPrefix + mocks[i].Request.Path
			l.logger.Debug("Applied versioned prefix",
				"original_path", originalPath,
				"versioned_path", mocks[i].Request.Path,
				"version", version,
				"prefix", versionedPrefix)
		}
		all = append(all, mocks...)
	}

	l.logger.Debug("Loaded versioned mocks from file", "file", filePath, "version", version, "prefix", versionedPrefix, "count", len(all))
	return all, nil
}

// extractPrefixFromFilename extracts the prefix from a filename
// e.g., "auth.yaml" -> "/auth", "users.yaml" -> "/users"
func (l *Loader) extractPrefixFromFilename(filePath string) string {
	filename := filepath.Base(filePath)
	// Remove .yaml extension
	name := strings.TrimSuffix(filename, ".yaml")
	// Add leading slash
	return "/" + name
}
