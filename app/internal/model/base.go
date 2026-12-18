package model

import (
	"time"

	"github.com/google/uuid"
)

// AuditFields groups timestamps, actors, and soft-delete state shared by
// persisted models. Services or repositories update these fields on writes.
type AuditFields struct {
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	CreatedBy *uuid.UUID `json:"created_by,omitempty" db:"created_by"`
	UpdatedAt *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	UpdatedBy *uuid.UUID `json:"updated_by,omitempty" db:"updated_by"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	DeletedBy *uuid.UUID `json:"deleted_by,omitempty" db:"deleted_by"`
	IsDeleted bool       `json:"is_deleted" db:"is_deleted"`
}

// Base contains the common ID and audit fields for persisted models.
type Base struct {
	AuditFields
	ID uuid.UUID `json:"id" db:"id"`
}

// MarkCreated initializes creation audit fields. A zero timestamp means now.
func (a *AuditFields) MarkCreated(actor uuid.UUID, at time.Time) {
	if at.IsZero() {
		at = time.Now()
	}
	a.CreatedAt = at.UTC()
	a.CreatedBy = actorID(actor)
}

// MarkUpdated records who changed the model and when.
func (a *AuditFields) MarkUpdated(actor uuid.UUID, at time.Time) {
	if at.IsZero() {
		at = time.Now()
	}
	at = at.UTC()
	a.UpdatedAt = &at
	a.UpdatedBy = actorID(actor)
}

// SoftDelete marks the model deleted without removing its database row.
func (a *AuditFields) SoftDelete(actor uuid.UUID, at time.Time) {
	if a.IsDeleted {
		return
	}
	if at.IsZero() {
		at = time.Now()
	}
	at = at.UTC()
	a.IsDeleted = true
	a.DeletedAt = &at
	a.DeletedBy = actorID(actor)
	a.MarkUpdated(actor, at)
}

func actorID(actor uuid.UUID) *uuid.UUID {
	if actor == uuid.Nil {
		return nil
	}
	return &actor
}

type Status string

const (
	StatusActive   Status = "Active"
	StatusInactive Status = "Inactive"
)

func (s Status) Valid() bool {
	return s == StatusActive || s == StatusInactive
}

// StatusFields can be embedded by models that have an active/inactive lifecycle.
type StatusFields struct {
	Status          Status     `json:"status" db:"status"`
	StatusChangedAt *time.Time `json:"status_changed_at,omitempty" db:"status_changed_at"`
	StatusChangedBy *uuid.UUID `json:"status_changed_by,omitempty" db:"status_changed_by"`
}

func NewStatusFields() StatusFields {
	return StatusFields{Status: StatusActive}
}

// ChangeStatus updates status and records the actor and time of the change.
func (s *StatusFields) ChangeStatus(next Status, actor uuid.UUID, at time.Time) bool {
	if !next.Valid() {
		return false
	}
	if at.IsZero() {
		at = time.Now()
	}
	at = at.UTC()
	s.Status = next
	s.StatusChangedAt = &at
	s.StatusChangedBy = actorID(actor)
	return true
}

// StatusBase composes identity, audit, and lifecycle fields for models whose
// records have an active/inactive status.
type StatusBase struct {
	Base
	StatusFields
}

func NewStatusBase() StatusBase {
	return StatusBase{StatusFields: NewStatusFields()}
}

// ChangeStatus also updates the standard audit fields for the status change.
func (b *StatusBase) ChangeStatus(next Status, actor uuid.UUID, at time.Time) bool {
	if at.IsZero() {
		at = time.Now()
	}
	at = at.UTC()
	if !b.StatusFields.ChangeStatus(next, actor, at) {
		return false
	}
	b.MarkUpdated(actor, at)
	return true
}

type PaginatedResponse[T any] struct {
	Data       []T `json:"data"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"totalPages"`
}
