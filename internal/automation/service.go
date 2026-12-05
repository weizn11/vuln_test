// Package automation coordinates label-driven document rendering jobs.
package automation

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/eventbus"
	"github.com/weizn11/atlas-local-docs/internal/grpcapi"
	"github.com/weizn11/atlas-local-docs/internal/store"
	processingv1 "github.com/weizn11/atlas-local-docs/proto/processing/v1"
)

const (
	// TopicDocumentLabelsChanged is published after a document label is stored.
	TopicDocumentLabelsChanged = "document.labels.changed"
	// EngineLabelName identifies the label that selects a rendering driver.
	EngineLabelName = "engine"
	// DeliveryCategory applies the regular settings composition rules.
	DeliveryCategory = "delivery"
	// ReviewCategory retains immutable baseline settings.
	ReviewCategory = "review"

	subscriberDataKey = "automation.subscriber"
	resultDataKey     = "automation.update_result"
	labelDataKey      = "label"
)

var (
	// ErrInvalidLabel identifies malformed label input.
	ErrInvalidLabel = errors.New("invalid document label")
	// ErrDispatch identifies a failure to notify the processing service.
	ErrDispatch = errors.New("automation dispatch failed")
)

// Label is a persisted document automation label.
type Label struct {
	DocumentID string `json:"document_id"`
	Name       string `json:"name"`
	Value      string `json:"value"`
	Category   string `json:"category"`
	UpdatedBy  string `json:"updated_by"`
	UpdatedAt  string `json:"updated_at"`
}

// DocumentLabel is an explicit alias for Label.
type DocumentLabel = Label

// UpdateLabelResult contains the stored label and its scheduled job.
type UpdateLabelResult struct {
	Label Label  `json:"label"`
	JobID string `json:"job_id"`
}

type labelUpdateResult struct {
	result UpdateLabelResult
	err    error
}

type labelSubscriber struct {
	db     *sql.DB
	client *grpcapi.Client
}

type subscriptionKey struct {
	bus    *eventbus.Bus
	db     *sql.DB
	client *grpcapi.Client
}

var subscribers = struct {
	sync.Mutex
	items map[subscriptionKey]*labelSubscriber
}{items: make(map[subscriptionKey]*labelSubscriber)}

// Service stores labels and publishes their change events.
type Service struct {
	bus        *eventbus.Bus
	subscriber *labelSubscriber
}

// NewService creates a label service. Services with the same dependencies share
// one bus subscription, so repeated construction does not duplicate jobs.
func NewService(db *sql.DB, client *grpcapi.Client, bus *eventbus.Bus) *Service {
	if bus == nil {
		bus = eventbus.Default()
	}
	key := subscriptionKey{bus: bus, db: db, client: client}
	subscribers.Lock()
	defer subscribers.Unlock()
	subscriber := subscribers.items[key]
	if subscriber == nil {
		subscriber = &labelSubscriber{db: db, client: client}
		bus.SubscribeContext(TopicDocumentLabelsChanged, subscriber.handle)
		subscribers.items[key] = subscriber
	}
	return &Service{bus: bus, subscriber: subscriber}
}

// UpdateLabel validates and upserts a document label, then schedules its render
// by publishing TopicDocumentLabelsChanged.
func (s *Service) UpdateLabel(ctx context.Context, workspaceSlug, documentID, actorID, name, value, category string) (UpdateLabelResult, error) {
	name = strings.TrimSpace(name)
	value = strings.TrimSpace(value)
	category = strings.TrimSpace(category)
	if name == "" {
		return UpdateLabelResult{}, fmt.Errorf("%w: name is required", ErrInvalidLabel)
	}
	if value == "" {
		return UpdateLabelResult{}, fmt.Errorf("%w: value is required", ErrInvalidLabel)
	}
	if category != DeliveryCategory && category != ReviewCategory {
		return UpdateLabelResult{}, fmt.Errorf("%w: category must be delivery or review", ErrInvalidLabel)
	}
	if actorID == "" {
		return UpdateLabelResult{}, fmt.Errorf("%w: actor is required", ErrInvalidLabel)
	}
	if s == nil || s.subscriber == nil || s.subscriber.db == nil {
		return UpdateLabelResult{}, errors.New("automation storage is not configured")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	db := s.subscriber.db
	workspace, err := store.WorkspaceBySlug(db, workspaceSlug)
	if err != nil {
		return UpdateLabelResult{}, fmt.Errorf("load workspace: %w", err)
	}
	if _, err := store.GetDocumentForWorkspace(db, workspace.ID, documentID); err != nil {
		return UpdateLabelResult{}, fmt.Errorf("load document: %w", err)
	}
	label := Label{
		DocumentID: documentID,
		Name:       name,
		Value:      value,
		Category:   category,
		UpdatedBy:  actorID,
		UpdatedAt:  time.Now().UTC().Format(time.RFC3339),
	}
	if _, err := db.ExecContext(ctx, `
		insert into document_labels (document_id, name, value, category, updated_by, updated_at)
		values (?, ?, ?, ?, ?, ?)
		on conflict(document_id, name, category) do update set
			value = excluded.value,
			updated_by = excluded.updated_by,
			updated_at = excluded.updated_at
	`, label.DocumentID, label.Name, label.Value, label.Category, label.UpdatedBy, label.UpdatedAt); err != nil {
		return UpdateLabelResult{}, fmt.Errorf("store document label: %w", err)
	}

	updates := make(chan labelUpdateResult, 1)
	s.bus.PublishContext(ctx, eventbus.Event{
		Topic:       TopicDocumentLabelsChanged,
		WorkspaceID: workspace.ID,
		DocumentID:  documentID,
		ActorID:     actorID,
		Data: map[string]any{
			labelDataKey:      label,
			"category":        category,
			subscriberDataKey: s.subscriber,
			resultDataKey:     updates,
		},
	})
	select {
	case update := <-updates:
		return update.result, update.err
	case <-ctx.Done():
		return UpdateLabelResult{Label: label}, ctx.Err()
	}
}

func (s *labelSubscriber) handle(ctx context.Context, event eventbus.Event) {
	if owner, ok := event.Data[subscriberDataKey].(*labelSubscriber); ok && owner != s {
		return
	}
	result := s.processEvent(ctx, event)
	if updates, ok := event.Data[resultDataKey].(chan labelUpdateResult); ok {
		select {
		case updates <- result:
		default:
		}
	}
}

func (s *labelSubscriber) processEvent(ctx context.Context, event eventbus.Event) labelUpdateResult {
	label := labelFromEvent(event)
	update := labelUpdateResult{result: UpdateLabelResult{Label: label}}
	if label.Category != DeliveryCategory && label.Category != ReviewCategory {
		update.err = fmt.Errorf("%w: category must be delivery or review", ErrInvalidLabel)
		return update
	}
	if s.db == nil {
		update.err = errors.New("automation storage is not configured")
		return update
	}
	document, err := store.GetDocumentForWorkspace(s.db, event.WorkspaceID, event.DocumentID)
	if err != nil {
		update.err = fmt.Errorf("load automation document: %w", err)
		return update
	}
	now := time.Now().UTC().Format(time.RFC3339)
	job := domain.ProcessingJob{
		ID:          "job-" + uuid.NewString(),
		WorkspaceID: event.WorkspaceID,
		RequestedBy: event.ActorID,
		Kind:        domain.JobKindAutomationRender,
		Payload: map[string]any{
			"document_id": event.DocumentID,
			"category":    label.Category,
			"strict":      label.Category == ReviewCategory,
		},
		Status:      "queued",
		AvailableAt: now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	outbox := domain.OutboxItem{
		ID:          "outbox-" + job.ID,
		JobID:       job.ID,
		Status:      "queued",
		AvailableAt: now,
		CreatedAt:   now,
	}
	if err := store.EnqueueProcessingJob(s.db, job, outbox); err != nil {
		update.err = fmt.Errorf("enqueue automation render: %w", err)
		return update
	}
	update.result.JobID = job.ID
	if s.client == nil || s.client.Jobs == nil {
		update.err = fmt.Errorf("%w: processing client is not configured", ErrDispatch)
		return update
	}
	dispatchCtx, cancel := s.client.InternalContext(ctx)
	defer cancel()
	if _, err := s.client.Jobs.Dispatch(dispatchCtx, &processingv1.DispatchJobRequest{
		WorkspaceSlug: document.WorkspaceSlug,
		JobId:         job.ID,
	}); err != nil {
		update.err = fmt.Errorf("%w: %v", ErrDispatch, err)
		return update
	}
	return update
}

func labelFromEvent(event eventbus.Event) Label {
	if label, ok := event.Data[labelDataKey].(Label); ok {
		return label
	}
	category, _ := event.Data["category"].(string)
	name, _ := event.Data["name"].(string)
	value, _ := event.Data["value"].(string)
	return Label{DocumentID: event.DocumentID, Name: name, Value: value, Category: category, UpdatedBy: event.ActorID}
}
