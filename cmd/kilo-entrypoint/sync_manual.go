package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"github.com/mbabic84/kilo-docker/pkg/utils"
)

// manualSyncFlags holds options for the one-shot `sync pull` and `sync push`
// commands.
type manualSyncFlags struct {
	deleteExtras bool
	yes          bool
}

// parseManualSyncFlags parses the flags accepted after `sync pull` or
// `sync push`. Unknown options and positional arguments are rejected.
func parseManualSyncFlags(args []string) (manualSyncFlags, error) {
	var flags manualSyncFlags
	for _, arg := range args {
		switch arg {
		case "--delete", "-D":
			flags.deleteExtras = true
		case "--yes", "-y":
			flags.yes = true
		default:
			return flags, fmt.Errorf("unknown option: %s", arg)
		}
	}
	return flags, nil
}

// canonicalSyncRelPath validates and cleans a relative sync path, rejecting
// absolute paths, traversal outside the config directory, and non-whitelisted
// cleaned paths.
func (s *Syncer) canonicalSyncRelPath(relPath string) (string, error) {
	if relPath == "" {
		return "", fmt.Errorf("empty sync path")
	}
	if filepath.IsAbs(relPath) {
		return "", fmt.Errorf("absolute path not allowed: %q", relPath)
	}
	cleaned := filepath.Clean(relPath)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q escapes kilo config directory", relPath)
	}
	if !s.isSyncedPath(cleaned) {
		return "", fmt.Errorf("%q is not a synced path", relPath)
	}
	return cleaned, nil
}

// ensureNoSymlinkParents rejects paths whose components under the Kilo config
// directory are symlinks (or non-directory intermediate components).
func (s *Syncer) ensureNoSymlinkParents(absPath string) error {
	rel, err := filepath.Rel(s.kiloConfigDir, absPath)
	if err != nil {
		return err
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("path %q escapes kilo config directory", absPath)
	}
	parts := strings.Split(rel, string(filepath.Separator))
	current := s.kiloConfigDir
	for i, part := range parts {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to follow symlink %s", rel)
		}
		if i < len(parts)-1 && !info.IsDir() {
			return fmt.Errorf("path component %s is not a directory", current)
		}
	}
	return nil
}

// writeSyncedFile writes content to a synced file without following a final
// symlink. Callers must validate parent components with ensureNoSymlinkParents.
func writeSyncedFile(absPath string, content []byte) error {
	// absPath is validated by absSyncPath (canonical, whitelisted, inside the
	// Kilo config dir); O_NOFOLLOW rejects a final symlink, so G304 is a
	// false positive for this validated write.
	//nolint:gosec // G304: path validated via absSyncPath; O_NOFOLLOW rejects symlink
	f, err := os.OpenFile(absPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(content); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// absSyncPath validates that relPath is a synced relative path and resolves it
// under the Kilo config directory without escaping that directory.
func (s *Syncer) absSyncPath(relPath string) (string, error) {
	canonical, err := s.canonicalSyncRelPath(relPath)
	if err != nil {
		return "", err
	}
	absPath := filepath.Join(s.kiloConfigDir, canonical)
	if err := s.ensureNoSymlinkParents(absPath); err != nil {
		return "", err
	}
	return absPath, nil
}

// confirmManualDeletion prints the deletion candidates and asks for
// confirmation unless yes is set. Only "y" or "yes" confirms.
func confirmManualDeletion(candidates []string, count int, yes bool, in io.Reader, out io.Writer, target string) bool {
	if len(candidates) == 0 {
		return false
	}
	if yes {
		return true
	}
	if count <= 0 {
		count = len(candidates)
	}
	_, _ = fmt.Fprintf(out, "The following %d %s will be deleted:\n", count, target)
	for _, candidate := range candidates {
		_, _ = fmt.Fprintf(out, "  %s\n", candidate)
	}
	_, _ = fmt.Fprintf(out, "Delete %d %s? [y/N]: ", count, target)
	if in == nil {
		_, _ = fmt.Fprintln(out)
		return false
	}
	var response string
	if _, err := fmt.Fscan(in, &response); err != nil {
		_, _ = fmt.Fprintln(out)
		return false
	}
	response = strings.ToLower(strings.TrimSpace(response))
	return response == "y" || response == "yes"
}

// pullManual copies remote documents into the local Kilo config directory.
// When deleteExtras is set, local synced files absent from the remote
// collection are deleted after confirmation (or immediately with yes).
func (s *Syncer) pullManual(deleteExtras, yes bool, in io.Reader, out io.Writer) error {
	if s.accessToken == "" {
		return fmt.Errorf("no sync tokens found — please run login first")
	}

	found, err := s.findCollection()
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("collection %q not found — nothing to pull", collectionName)
	}

	docs, err := s.listDocuments()
	if err != nil {
		return fmt.Errorf("listing documents: %w", err)
	}
	if s.authExpired {
		return fmt.Errorf("auth expired")
	}

	utils.Log("[ainstruct-sync] Pulling %d document(s) from remote...\n", len(docs), utils.WithOutput())

	remotePaths := make(map[string]struct{})
	pulled := 0
	failed := 0

	for i, doc := range docs {
		pulledDoc, failedDoc, err := s.pullDocument(doc, remotePaths, i+1, len(docs))
		if err != nil {
			return err
		}
		if pulledDoc {
			pulled++
		}
		if failedDoc {
			failed++
		}
	}

	deleted := 0
	if deleteExtras {
		deletedDocs, failedDocs, err := s.deletePullExtras(remotePaths, yes, in, out)
		if err != nil {
			return err
		}
		deleted = deletedDocs
		failed += failedDocs
	}

	utils.Log("[ainstruct-sync] Pull complete: %d pulled, %d deleted, %d failed\n", pulled, deleted, failed, utils.WithOutput())
	if failed > 0 {
		return fmt.Errorf("%d operation(s) failed", failed)
	}
	return nil
}

// pullDocument fetches one remote document and writes it locally. It records
// the path in remotePaths before fetching so a fetch/parse failure never makes
// a remote-backed local file look like a deletion candidate.
func (s *Syncer) pullDocument(doc document, remotePaths map[string]struct{}, index, total int) (pulled, failed bool, err error) {
	rawRelPath := doc.Metadata["local_path"]
	if rawRelPath == "" {
		return false, false, nil
	}
	relPath, err := s.canonicalSyncRelPath(rawRelPath)
	if err != nil {
		utils.LogWarn("[ainstruct-sync] Pull: skipping invalid path %q: %v\n", rawRelPath, err)
		return false, false, nil
	}
	remotePaths[relPath] = struct{}{}
	utils.Log("[ainstruct-sync] Pulling %d/%d: %s\n", index, total, relPath, utils.WithOutput())

	docData, err := s.apiRequest("GET", "/documents/"+doc.DocumentID, nil)
	if err != nil {
		utils.LogError("[ainstruct-sync] Failed to pull %s: %v\n", relPath, err, utils.WithOutput())
		if s.authExpired {
			return false, false, fmt.Errorf("auth expired")
		}
		return false, true, nil
	}
	var fullDoc struct {
		Content *string `json:"content"`
	}
	if err := json.Unmarshal(docData, &fullDoc); err != nil {
		utils.LogError("[ainstruct-sync] Failed to parse %s: %v\n", relPath, err, utils.WithOutput())
		return false, true, nil
	}
	if fullDoc.Content == nil {
		utils.Log("[ainstruct-sync] Pull: %s skipped — missing content\n", relPath)
		return false, false, nil
	}
	content := []byte(*fullDoc.Content)

	absPath, err := s.absSyncPath(relPath)
	if err != nil {
		utils.LogError("[ainstruct-sync] Failed to resolve %s: %v\n", relPath, err, utils.WithOutput())
		return false, true, nil
	}
	if err := os.MkdirAll(filepath.Dir(absPath), 0o700); err != nil {
		utils.LogError("[ainstruct-sync] Failed to create directory for %s: %v\n", relPath, err, utils.WithOutput())
		return false, true, nil
	}
	if err := writeSyncedFile(absPath, content); err != nil {
		utils.LogError("[ainstruct-sync] Failed to write %s: %v\n", relPath, err, utils.WithOutput())
		return false, true, nil
	}
	hashErr := s.hashSet(relPath, doc.ContentHash)
	if hashErr != nil {
		utils.LogWarn("[ainstruct-sync] Warning: hash update failed for %s: %v\n", relPath, hashErr)
	}
	localHashErr := s.localHashSet(relPath, computeLocalHash(content))
	if localHashErr != nil {
		utils.LogWarn("[ainstruct-sync] Warning: local hash update failed for %s: %v\n", relPath, localHashErr)
	}
	utils.Log("[ainstruct-sync] Pulled: %s\n", relPath)
	if hashErr != nil || localHashErr != nil {
		return true, true, nil
	}
	return true, false, nil
}

// deletePullExtras deletes local synced files absent from the remote
// collection after confirmation (or immediately with yes).
func (s *Syncer) deletePullExtras(remotePaths map[string]struct{}, yes bool, in io.Reader, out io.Writer) (deleted, failed int, err error) {
	localFiles, err := s.listLocalSyncFiles()
	if err != nil {
		return 0, 0, fmt.Errorf("listing local sync files: %w", err)
	}
	var extras []string
	for _, relPath := range localFiles {
		if _, ok := remotePaths[relPath]; !ok {
			extras = append(extras, relPath)
		}
	}
	sort.Strings(extras)
	if len(extras) == 0 {
		return 0, 0, nil
	}
	if !confirmManualDeletion(extras, len(extras), yes, in, out, "local file(s)") {
		utils.Log("[ainstruct-sync] Deletions skipped\n", utils.WithOutput())
		return 0, 0, nil
	}
	utils.Log("[ainstruct-sync] Deleting %d local file(s)...\n", len(extras), utils.WithOutput())
	for i, relPath := range extras {
		utils.Log("[ainstruct-sync] Deleting local %d/%d: %s\n", i+1, len(extras), relPath, utils.WithOutput())
		if err := s.deleteLocalSyncFile(relPath); err != nil {
			utils.LogError("[ainstruct-sync] Failed to delete local %s: %v\n", relPath, err, utils.WithOutput())
			failed++
			continue
		}
		deleted++
	}
	return deleted, failed, nil
}

// pushManual pushes all local synced files to the remote collection.
// When deleteExtras is set, remote documents whose whitelisted local_path is
// absent locally are deleted after confirmation (or immediately with yes).
func (s *Syncer) pushManual(deleteExtras, yes bool, in io.Reader, out io.Writer) error {
	if s.accessToken == "" {
		return fmt.Errorf("no sync tokens found — please run login first")
	}
	if err := s.ensureCollection(); err != nil {
		return err
	}

	localFiles, err := s.listLocalSyncFiles()
	if err != nil {
		return fmt.Errorf("listing local sync files: %w", err)
	}

	localPaths := make(map[string]struct{}, len(localFiles))
	for _, relPath := range localFiles {
		localPaths[relPath] = struct{}{}
	}

	if len(localFiles) > 0 {
		utils.Log("[ainstruct-sync] Pushing %d local file(s) to remote...\n", len(localFiles), utils.WithOutput())
	}

	if len(localFiles) == 0 && !deleteExtras {
		utils.Log("[ainstruct-sync] Push complete: 0 pushed, 0 unchanged, 0 deleted, 0 failed\n", utils.WithOutput())
		return nil
	}

	var allDocs []document
	pushed, unchanged, failed := 0, 0, 0
	allDocs, pushed, unchanged, failed, err = s.pushLocalFilesLocked(localFiles)
	if err != nil {
		return err
	}

	deleted := 0
	if deleteExtras {
		deletedDocs, failedDocs, err := s.deletePushExtras(allDocs, localPaths, yes, in, out)
		if err != nil {
			return err
		}
		deleted = deletedDocs
		failed += failedDocs
	}

	utils.Log("[ainstruct-sync] Push complete: %d pushed, %d unchanged, %d deleted, %d failed\n", pushed, unchanged, deleted, failed, utils.WithOutput())
	if failed > 0 {
		return fmt.Errorf("%d operation(s) failed", failed)
	}
	return nil
}

// pushLocalFilesLocked acquires the sync lock once, lists documents once, and
// force-pushes all local files using that snapshot. The returned document slice
// is normalized to non-nil so it can be reused for deletion planning. It
// reports how many files were uploaded, left unchanged, or failed.
func (s *Syncer) pushLocalFilesLocked(localFiles []string) (allDocs []document, pushed, unchanged, failed int, err error) {
	lock, err := utils.Acquire(s.lockFile, true)
	if err != nil {
		return nil, 0, 0, 0, fmt.Errorf("acquiring sync lock: %w", err)
	}
	defer lock.Release() //nolint:errcheck // best-effort release

	allDocs, err = s.listDocuments()
	if err != nil {
		return nil, 0, 0, 0, fmt.Errorf("listing documents: %w", err)
	}
	if s.authExpired {
		return nil, 0, 0, 0, fmt.Errorf("auth expired")
	}
	if allDocs == nil {
		allDocs = []document{}
	}

	for i, relPath := range localFiles {
		utils.Log("[ainstruct-sync] Pushing %d/%d: %s\n", i+1, len(localFiles), relPath, utils.WithOutput())
		absPath, err := s.absSyncPath(relPath)
		if err != nil {
			utils.LogError("[ainstruct-sync] Failed to resolve %s: %v\n", relPath, err, utils.WithOutput())
			failed++
			continue
		}
		uploaded, err := s.syncFileForcedLocked(absPath, allDocs)
		if err != nil {
			if s.authExpired {
				return nil, 0, 0, 0, fmt.Errorf("auth expired")
			}
			utils.LogError("[ainstruct-sync] Failed to push %s: %v\n", relPath, err, utils.WithOutput())
			failed++
			continue
		}
		if uploaded {
			pushed++
		} else {
			unchanged++
		}
	}
	return allDocs, pushed, unchanged, failed, nil
}

// deletePushExtras deletes remote documents whose whitelisted local_path is
// absent locally, after confirmation (or immediately with yes). It receives
// the already-fetched document list.
func (s *Syncer) deletePushExtras(docs []document, localPaths map[string]struct{}, yes bool, in io.Reader, out io.Writer) (deleted, failed int, err error) {
	extrasByPath := make(map[string][]document)
	for _, doc := range docs {
		rawRelPath := doc.Metadata["local_path"]
		if rawRelPath == "" {
			continue
		}
		relPath, err := s.canonicalSyncRelPath(rawRelPath)
		if err != nil {
			utils.LogWarn("[ainstruct-sync] Push: skipping invalid path %q: %v\n", rawRelPath, err)
			continue
		}
		if _, ok := localPaths[relPath]; ok {
			continue
		}
		extrasByPath[relPath] = append(extrasByPath[relPath], doc)
	}
	var extras []string
	for relPath := range extrasByPath {
		extras = append(extras, relPath)
	}
	sort.Strings(extras)
	if len(extras) == 0 {
		return 0, 0, nil
	}
	totalDocs := 0
	for _, docs := range extrasByPath {
		totalDocs += len(docs)
	}
	if !confirmManualDeletion(extras, totalDocs, yes, in, out, "remote document(s)") {
		utils.Log("[ainstruct-sync] Deletions skipped\n", utils.WithOutput())
		return 0, 0, nil
	}
	utils.Log("[ainstruct-sync] Deleting %d remote document(s) across %d path(s)...\n", totalDocs, len(extras), utils.WithOutput())
	for i, relPath := range extras {
		utils.Log("[ainstruct-sync] Deleting remote path %d/%d: %s\n", i+1, len(extras), relPath, utils.WithOutput())
		pathFailed := false
		for _, doc := range extrasByPath[relPath] {
			if err := s.deleteRemoteDocument(doc, relPath); err != nil {
				if s.authExpired {
					return 0, 0, fmt.Errorf("auth expired")
				}
				utils.LogError("[ainstruct-sync] Failed to delete remote %s (%s): %v\n", relPath, utils.RedactID(doc.DocumentID), err, utils.WithOutput())
				failed++
				pathFailed = true
			}
		}
		if !pathFailed {
			deleted++
		}
	}
	return deleted, failed, nil
}

// clearHashEntries removes both hash cache entries for a path, warning on
// each failure and returning the first failure so callers can report it.
func (s *Syncer) clearHashEntries(relPath string) error {
	var firstErr error
	if err := s.hashDelete(relPath); err != nil {
		utils.LogWarn("[ainstruct-sync] Warning: hash delete failed for %s: %v\n", relPath, err)
		firstErr = fmt.Errorf("hash delete failed for %s: %w", relPath, err)
	}
	if err := s.localHashDelete(relPath); err != nil {
		utils.LogWarn("[ainstruct-sync] Warning: local hash delete failed for %s: %v\n", relPath, err)
		if firstErr == nil {
			firstErr = fmt.Errorf("local hash delete failed for %s: %w", relPath, err)
		}
	}
	return firstErr
}

// deleteLocalSyncFile removes a synced local file and clears its hash cache
// entries. Directories and non-whitelisted paths are never removed.
func (s *Syncer) deleteLocalSyncFile(relPath string) error {
	absPath, err := s.absSyncPath(relPath)
	if err != nil {
		return err
	}
	info, err := os.Lstat(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("stat %s: %w", relPath, err)
	}
	if info.IsDir() {
		return fmt.Errorf("refusing to delete directory %s", relPath)
	}
	if err := os.Remove(absPath); err != nil {
		return fmt.Errorf("removing %s: %w", relPath, err)
	}
	if err := s.clearHashEntries(relPath); err != nil {
		return err
	}
	utils.Log("[ainstruct-sync] Deleted local file: %s\n", relPath)
	return nil
}

// deleteRemoteDocument deletes a single remote document by ID and clears its
// hash cache entries for the canonical relPath supplied by the caller.
func (s *Syncer) deleteRemoteDocument(doc document, relPath string) error {
	if _, err := s.apiRequest("DELETE", "/documents/"+doc.DocumentID, nil); err != nil {
		return err
	}
	if s.authExpired {
		return fmt.Errorf("auth expired")
	}
	if err := s.clearHashEntries(relPath); err != nil {
		return err
	}
	utils.Log("[ainstruct-sync] Deleted remote document: %s\n", relPath)
	return nil
}
