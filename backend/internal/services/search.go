package services

import (
	"github.com/meilisearch/meilisearch-go"
)

type SearchService struct {
	client meilisearch.ServiceManager
}

type SearchResult struct {
	Cases     []map[string]interface{} `json:"cases,omitempty"`
	Documents []map[string]interface{} `json:"documents,omitempty"`
}

func NewSearchService(client meilisearch.ServiceManager) *SearchService {
	return &SearchService{client: client}
}

func (s *SearchService) InitializeIndexes() error {
	// Create cases index
	_, err := s.client.CreateIndex(&meilisearch.IndexConfig{
		Uid:        "cases",
		PrimaryKey: "id",
	})
	if err != nil && err.Error() != "index_already_exists" {
		return err
	}

	// Create documents index
	_, err = s.client.CreateIndex(&meilisearch.IndexConfig{
		Uid:        "documents",
		PrimaryKey: "id",
	})
	if err != nil && err.Error() != "index_already_exists" {
		return err
	}

	// Configure searchable attributes
	casesIndex := s.client.Index("cases")
	casesIndex.UpdateSearchableAttributes(&[]string{"title", "description", "lawyer_name", "client_name"})

	documentsIndex := s.client.Index("documents")
	documentsIndex.UpdateSearchableAttributes(&[]string{"file_name", "case_title"})

	return nil
}

func (s *SearchService) Search(query string, searchType string, limit int64) (*SearchResult, error) {
	results := &SearchResult{}

	// if searchType == "all" || searchType == "cases" {
	// 	casesIndex := s.client.Index("cases")
	// 	caseResults, err := casesIndex.Search(query, &meilisearch.SearchRequest{
	// 		Limit: limit,
	// 	})
	// 	if err == nil {
	// 		results.Cases = convertToMapSlice(caseResults.Hits)
	// 	}
	// }

	// if searchType == "all" || searchType == "documents" {
	// 	documentsIndex := s.client.Index("documents")
	// 	docResults, err := documentsIndex.Search(query, &meilisearch.SearchRequest{
	// 		Limit: limit,
	// 	})
	// 	if err == nil {
	// 		results.Documents = docResults.Hits
	// 	}
	// }

	return results, nil
}

// func (s *SearchService) IndexCase(caseItem models.Case) error {
// 	casesIndex := s.client.Index("cases")

// 	document := map[string]interface{}{
// 		"id":          caseItem.ID,
// 		"title":       caseItem.Title,
// 		"description": caseItem.Description,
// 		"status":      caseItem.Status,
// 		"priority":    caseItem.Priority,
// 		"lawyer_name": caseItem.Lawyer.FirstName + " " + caseItem.Lawyer.LastName,
// 		"client_name": caseItem.Client.FirstName + " " + caseItem.Client.LastName,
// 		"created_at":  caseItem.CreatedAt,
// 	}

// 	_, err := casesIndex.AddDocuments([]map[string]interface{}{document})
// 	return err
// }

// func (s *SearchService) IndexDocument(document models.Document) error {
// 	documentsIndex := s.client.Index("documents")

// 	doc := map[string]interface{}{
// 		"id":         document.ID,
// 		"file_name":  document.FileName,
// 		"case_id":    document.CaseID,
// 		"case_title": document.Case.Title,
// 		"mime_type":  document.MimeType,
// 		"file_size":  document.FileSize,
// 		"created_at": document.CreatedAt,
// 	}

// 	_, err := documentsIndex.AddDocuments([]map[string]interface{}{doc})
// 	return err
// }

func convertToMapSlice(hits []interface{}) []map[string]interface{} {
	var out []map[string]interface{}
	for _, h := range hits {
		if m, ok := h.(map[string]interface{}); ok {
			out = append(out, m)
		}
	}
	return out
}
