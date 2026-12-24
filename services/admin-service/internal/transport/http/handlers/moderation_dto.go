package handlers

import (
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/moderation"
)

type ModerationQueueItemResponse struct {
	ID           uint   `json:"id"`
	EntityType   string `json:"entityType"`
	EntityID     uint   `json:"entityId"`
	AuthorID     uint   `json:"authorId"`
	Snapshot     string `json:"snapshot"`
	ReportsCount int64  `json:"reportsCount"`
	CreatedAt    string `json:"createdAt"`
}

// ModerationCaseResponse — тикет модерации в ответе панели.
type ModerationCaseResponse struct {
	ID         uint   `json:"id"`
	EntityType string `json:"entityType"`
	EntityID   uint   `json:"entityId"`
	AuthorID   uint   `json:"authorId"`
	// Snapshot — JSON объекта на момент создания тикета.
	Snapshot string `json:"snapshot"`
	Status   string `json:"status"`
	Type     string `json:"type"`
	// ModeratorID — null, если тикет никому не назначен.
	ModeratorID *uint  `json:"moderatorId"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
	Verdict     string `json:"verdict"`
}

type ModerationCasesPageResponse struct {
	Items    []ModerationCaseResponse `json:"items"`
	Total    int64                    `json:"total"`
	Page     int                      `json:"page"`
	PageSize int                      `json:"pageSize"`
}

func mapModerationCase(c moderation.Case) ModerationCaseResponse {
	res := ModerationCaseResponse{
		ID:         c.ID,
		EntityType: c.EntityType,
		EntityID:   c.EntityID,
		AuthorID:   c.AuthorID,
		Snapshot:   c.Snapshot,
		Status:     c.Status,
		Type:       c.Type,
		CreatedAt:  c.CreatedAt,
		UpdatedAt:  c.UpdatedAt,
		Verdict:    c.Verdict,
	}
	if c.ModeratorID != 0 {
		id := c.ModeratorID
		res.ModeratorID = &id
	}
	return res
}

func mapModerationCases(items []moderation.Case) []ModerationCaseResponse {
	out := make([]ModerationCaseResponse, len(items))
	for i, item := range items {
		out[i] = mapModerationCase(item)
	}
	return out
}
