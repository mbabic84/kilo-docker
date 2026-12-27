package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestListDocumentsPagination(t *testing.T) {
	allDocs := make([]document, 74)
	for i := range allDocs {
		allDocs[i] = document{
			DocumentID: fmt.Sprintf("doc-%02d", i),
			Metadata:   map[string]string{"local_path": fmt.Sprintf("rules/file-%02d.md", i)},
		}
	}

	type listReq struct {
		collectionID string
		limit        string
		offset       string
	}
	var mu sync.Mutex
	var reqs []listReq
	s, _ := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/documents" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		limit := 50
		offset := 0
		if v := r.URL.Query().Get("limit"); v != "" {
			_, _ = fmt.Sscanf(v, "%d", &limit)
		}
		if v := r.URL.Query().Get("offset"); v != "" {
			_, _ = fmt.Sscanf(v, "%d", &offset)
		}
		if limit <= 0 {
			limit = 50
		}
		if offset > len(allDocs) {
			offset = len(allDocs)
		}
		end := offset + limit
		if end > len(allDocs) {
			end = len(allDocs)
		}
		q := r.URL.Query()
		mu.Lock()
		reqs = append(reqs, listReq{
			collectionID: q.Get("collection_id"),
			limit:        q.Get("limit"),
			offset:       q.Get("offset"),
		})
		mu.Unlock()
		_ = json.NewEncoder(w).Encode(documentsResponse{
			Documents: allDocs[offset:end],
			Total:     len(allDocs),
			Limit:     limit,
			Offset:    offset,
		})
	})
	s.collectionID = "col-1"

	docs, err := s.listDocuments()
	if err != nil {
		t.Fatalf("listDocuments error: %v", err)
	}
	if len(docs) != len(allDocs) {
		t.Fatalf("got %d documents, want %d", len(docs), len(allDocs))
	}
	for i := range allDocs {
		if docs[i].DocumentID != allDocs[i].DocumentID {
			t.Errorf("docs[%d].DocumentID = %q, want %q", i, docs[i].DocumentID, allDocs[i].DocumentID)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if len(reqs) != 2 {
		t.Fatalf("GET /documents called %d times, want 2", len(reqs))
	}
	wantOffsets := []string{"0", "50"}
	for i, req := range reqs {
		if req.collectionID != "col-1" {
			t.Errorf("req[%d] collection_id = %q, want col-1", i, req.collectionID)
		}
		if req.limit != "50" {
			t.Errorf("req[%d] limit = %q, want 50", i, req.limit)
		}
		if req.offset != wantOffsets[i] {
			t.Errorf("req[%d] offset = %q, want %q", i, req.offset, wantOffsets[i])
		}
	}
}

func TestListDocumentsPaginationEdgeCases(t *testing.T) {
	makeDocs := func(n int, prefix string) []document {
		docs := make([]document, n)
		for i := range docs {
			docs[i] = document{
				DocumentID: fmt.Sprintf("%s-%03d", prefix, i),
				Metadata:   map[string]string{"local_path": fmt.Sprintf("rules/%s-%03d.md", prefix, i)},
			}
		}
		return docs
	}

	t.Run("exact page boundary", func(t *testing.T) {
		all := makeDocs(50, "doc")
		var requests int32
		s, _ := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&requests, 1)
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: all, Total: 50, Limit: 50, Offset: 0})
		})
		s.collectionID = "col-1"
		docs, err := s.listDocuments()
		if err != nil {
			t.Fatalf("listDocuments error: %v", err)
		}
		if len(docs) != 50 || int(atomic.LoadInt32(&requests)) != 1 {
			t.Errorf("len=%d requests=%d, want 50/1", len(docs), int(atomic.LoadInt32(&requests)))
		}
	})

	t.Run("missing total full page then empty", func(t *testing.T) {
		all := makeDocs(50, "doc")
		var requests int32
		s, _ := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&requests, 1)
			offset := 0
			if v := r.URL.Query().Get("offset"); v != "" {
				_, _ = fmt.Sscanf(v, "%d", &offset)
			}
			var page []document
			if offset == 0 {
				page = all
			}
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: page, Total: 0, Limit: 50, Offset: offset})
		})
		s.collectionID = "col-1"
		docs, err := s.listDocuments()
		if err != nil {
			t.Fatalf("listDocuments error: %v", err)
		}
		if len(docs) != 50 || int(atomic.LoadInt32(&requests)) != 2 {
			t.Errorf("len=%d requests=%d, want 50/2", len(docs), int(atomic.LoadInt32(&requests)))
		}
	})

	t.Run("missing total short page", func(t *testing.T) {
		all := makeDocs(10, "doc")
		var requests int32
		s, _ := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&requests, 1)
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: all, Total: 0, Limit: 50, Offset: 0})
		})
		s.collectionID = "col-1"
		docs, err := s.listDocuments()
		if err != nil {
			t.Fatalf("listDocuments error: %v", err)
		}
		if len(docs) != 10 || int(atomic.LoadInt32(&requests)) != 1 {
			t.Errorf("len=%d requests=%d, want 10/1", len(docs), int(atomic.LoadInt32(&requests)))
		}
	})

	t.Run("empty page before total", func(t *testing.T) {
		s, _ := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: nil, Total: 10, Limit: 50, Offset: 0})
		})
		s.collectionID = "col-1"
		if _, err := s.listDocuments(); err == nil {
			t.Fatal("expected error for empty page before total")
		}
	})

	t.Run("duplicate page", func(t *testing.T) {
		all := makeDocs(50, "doc")
		s, _ := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: all, Total: 100, Limit: 50, Offset: 0})
		})
		s.collectionID = "col-1"
		if _, err := s.listDocuments(); err == nil {
			t.Fatal("expected error for repeated document IDs")
		}
	})

	t.Run("second page http error", func(t *testing.T) {
		all := makeDocs(50, "doc")
		s, _ := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
			offset := 0
			if v := r.URL.Query().Get("offset"); v != "" {
				_, _ = fmt.Sscanf(v, "%d", &offset)
			}
			if offset == 0 {
				_ = json.NewEncoder(w).Encode(documentsResponse{Documents: all, Total: 60, Limit: 50, Offset: 0})
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
		})
		s.collectionID = "col-1"
		if _, err := s.listDocuments(); err == nil {
			t.Fatal("expected error for second page HTTP failure")
		}
	})

	t.Run("second page malformed json", func(t *testing.T) {
		all := makeDocs(50, "doc")
		s, _ := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
			offset := 0
			if v := r.URL.Query().Get("offset"); v != "" {
				_, _ = fmt.Sscanf(v, "%d", &offset)
			}
			if offset == 0 {
				_ = json.NewEncoder(w).Encode(documentsResponse{Documents: all, Total: 60, Limit: 50, Offset: 0})
				return
			}
			_, _ = w.Write([]byte("not json"))
		})
		s.collectionID = "col-1"
		if _, err := s.listDocuments(); err == nil {
			t.Fatal("expected error for malformed second page")
		}
	})
}

func TestDuplicateCleanupAcrossPages(t *testing.T) {
	older := flexTime{Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	newer := flexTime{Time: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)}

	makeDocs := func() []document {
		docs := make([]document, 52)
		for i := range docs {
			docs[i] = document{
				DocumentID:  fmt.Sprintf("doc-%02d", i),
				ContentHash: "h",
				CreatedAt:   older,
				Metadata:    map[string]string{"local_path": fmt.Sprintf("rules/file-%02d.md", i)},
			}
		}
		docs[0] = document{
			DocumentID:  "doc-old",
			ContentHash: "old",
			CreatedAt:   older,
			Metadata:    map[string]string{"local_path": "rules/dup.md"},
		}
		docs[50] = document{
			DocumentID:  "doc-new",
			ContentHash: "new",
			CreatedAt:   newer,
			Metadata:    map[string]string{"local_path": "rules/dup.md"},
		}
		return docs
	}

	newServer := func(t *testing.T) (*Syncer, *[]string, *sync.Mutex) {
		t.Helper()
		allDocs := makeDocs()
		var mu sync.Mutex
		var deleted []string
		s, _ := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == "GET" && r.URL.Path == "/documents":
				limit := 50
				offset := 0
				if v := r.URL.Query().Get("limit"); v != "" {
					_, _ = fmt.Sscanf(v, "%d", &limit)
				}
				if v := r.URL.Query().Get("offset"); v != "" {
					_, _ = fmt.Sscanf(v, "%d", &offset)
				}
				if offset > len(allDocs) {
					offset = len(allDocs)
				}
				end := offset + limit
				if end > len(allDocs) {
					end = len(allDocs)
				}
				_ = json.NewEncoder(w).Encode(documentsResponse{
					Documents: allDocs[offset:end],
					Total:     len(allDocs),
					Limit:     limit,
					Offset:    offset,
				})
			case r.Method == "DELETE" && strings.HasPrefix(r.URL.Path, "/documents/"):
				mu.Lock()
				deleted = append(deleted, strings.TrimPrefix(r.URL.Path, "/documents/"))
				mu.Unlock()
				w.WriteHeader(http.StatusOK)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		})
		s.collectionID = "col-1"
		return s, &deleted, &mu
	}

	t.Run("cleanupDuplicates", func(t *testing.T) {
		s, deleted, mu := newServer(t)
		if err := s.cleanupDuplicates(); err != nil {
			t.Fatalf("cleanupDuplicates error: %v", err)
		}
		mu.Lock()
		defer mu.Unlock()
		if len(*deleted) != 1 || (*deleted)[0] != "doc-old" {
			t.Errorf("deleted = %v, want [doc-old]", *deleted)
		}
	})

	t.Run("deduplicateByPath", func(t *testing.T) {
		s, deleted, mu := newServer(t)
		if err := s.deduplicateByPath("rules/dup.md", nil); err != nil {
			t.Fatalf("deduplicateByPath error: %v", err)
		}
		mu.Lock()
		defer mu.Unlock()
		if len(*deleted) != 1 || (*deleted)[0] != "doc-old" {
			t.Errorf("deleted = %v, want [doc-old]", *deleted)
		}
	})
}
