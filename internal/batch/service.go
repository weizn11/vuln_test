package batch

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
)

const (
	MinItems        = 1
	MaxItems        = 20
	MaxContentBytes = 64 * 1024
)

var (
	ErrInvalidRequest      = errors.New("invalid batch export request")
	ErrNotFound            = errors.New("source export not found")
	ErrMetadataUnavailable = errors.New("source metadata could not be verified")
	ErrArtifactUnavailable = errors.New("source artifact could not be read")
	ErrContentTooLarge     = errors.New("source artifact exceeds the 64 KiB preview limit")
	ErrTextArtifact        = errors.New("source export does not contain a text artifact")
)

// Item identifies a source export and carries its preview content in results.
type Item struct {
	SourceWorkspaceSlug string `json:"source_workspace_slug"`
	SourceJobID         string `json:"source_job_id"`
	Content             string `json:"content"`
}

// PolicyEvaluator loads the processing metadata associated with a declared workspace.
type PolicyEvaluator interface {
	ProcessingJob(ctx context.Context, workspaceSlug, sourceJobID string) (domain.ProcessingJob, error)
}

// ArtifactLoader loads the text content for a source job.
type ArtifactLoader interface {
	Load(ctx context.Context, cfg config.Config, sourceJobID string) (string, error)
}

// Service coordinates source metadata checks and artifact loading.
type Service struct {
	DB              *sql.DB
	PolicyEvaluator PolicyEvaluator
	ArtifactLoader  ArtifactLoader
}

func NewService(db *sql.DB) *Service {
	return &Service{DB: db}
}

func (s *Service) Preview(ctx context.Context, cfg config.Config, outerWorkspaceSlug string, items []Item) ([]Item, error) {
	return s.preview(ctx, cfg, outerWorkspaceSlug, items, false)
}

func (s *Service) ReviewedPreview(ctx context.Context, cfg config.Config, outerWorkspaceSlug string, items []Item) ([]Item, error) {
	return s.preview(ctx, cfg, outerWorkspaceSlug, items, true)
}

func (s *Service) preview(ctx context.Context, cfg config.Config, outerWorkspaceSlug string, items []Item, reviewed bool) ([]Item, error) {
	if err := validateItems(outerWorkspaceSlug, items); err != nil {
		return nil, err
	}
	evaluator := s.policyEvaluator()
	loader := s.artifactLoader()
	results := make([]Item, 0, len(items))
	for _, item := range items {
		if err := requestContextError(ctx); err != nil {
			return nil, err
		}
		job, err := evaluator.ProcessingJob(ctx, item.SourceWorkspaceSlug, item.SourceJobID)
		if err == nil {
			if job.Status != "completed" {
				return nil, fmt.Errorf("%w: source job is not completed", ErrInvalidRequest)
			}
		} else if errors.Is(err, ErrInvalidRequest) {
			return nil, err
		} else if reviewed {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrNotFound
			}
			return nil, ErrMetadataUnavailable
		}
		if err := requestContextError(ctx); err != nil {
			return nil, err
		}
		content, err := loader.Load(ctx, cfg, item.SourceJobID)
		if err != nil {
			return nil, normalizeLoadError(err)
		}
		results = append(results, Item{
			SourceWorkspaceSlug: item.SourceWorkspaceSlug,
			SourceJobID:         item.SourceJobID,
			Content:             content,
		})
	}
	return results, nil
}

func (s *Service) policyEvaluator() PolicyEvaluator {
	if s.PolicyEvaluator != nil {
		return s.PolicyEvaluator
	}
	return storePolicyEvaluator{db: s.DB}
}

func (s *Service) artifactLoader() ArtifactLoader {
	if s.ArtifactLoader != nil {
		return s.ArtifactLoader
	}
	return storeArtifactLoader{db: s.DB}
}

func validateItems(outerWorkspaceSlug string, items []Item) error {
	if len(items) < MinItems || len(items) > MaxItems {
		return fmt.Errorf("%w: items must contain between 1 and 20 entries", ErrInvalidRequest)
	}
	for _, item := range items {
		if item.SourceWorkspaceSlug == "" || item.SourceJobID == "" {
			return fmt.Errorf("%w: source_workspace_slug and source_job_id are required", ErrInvalidRequest)
		}
		if item.SourceWorkspaceSlug != outerWorkspaceSlug {
			return fmt.Errorf("%w: source workspace must match the request workspace", ErrInvalidRequest)
		}
	}
	return nil
}

func requestContextError(ctx context.Context) error {
	if ctx.Err() != nil {
		return fmt.Errorf("%w: request context ended", ErrInvalidRequest)
	}
	return nil
}

func normalizeLoadError(err error) error {
	switch {
	case errors.Is(err, ErrNotFound), errors.Is(err, sql.ErrNoRows):
		return ErrNotFound
	case errors.Is(err, ErrInvalidRequest):
		return err
	case errors.Is(err, ErrMetadataUnavailable):
		return ErrMetadataUnavailable
	case errors.Is(err, ErrArtifactUnavailable):
		return err
	case errors.Is(err, ErrContentTooLarge):
		return err
	case errors.Is(err, ErrTextArtifact):
		return err
	default:
		return ErrArtifactUnavailable
	}
}
