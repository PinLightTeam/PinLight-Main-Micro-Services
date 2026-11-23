// Package moderationadmin — клиент ModerationAdminService moderation-service.
// Ходит сюда только admin-service: он оркестрирует запросы панели.
package moderationadmin

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	pb "github.com/RealTimeMap/RealTimeMap-backend/pkg/pb/moderationadmin"
)

type Config struct {
	Address string        `yaml:"address" env:"MODERATION_ADMIN_ADDRESS"`
	Timeout time.Duration `yaml:"timeout" env:"MODERATION_ADMIN_TIMEOUT" env-default:"3s"`
}

type Client struct {
	conn    *grpc.ClientConn
	api     pb.ModerationAdminServiceClient
	timeout time.Duration
}

func NewClient(cfg Config) (*Client, error) {
	conn, err := grpc.NewClient(cfg.Address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("could not connect to ModerationAdminService: %w", err)
	}
	return &Client{
		conn:    conn,
		api:     pb.NewModerationAdminServiceClient(conn),
		timeout: cfg.Timeout,
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

var (
	ErrServiceUnavailable = errors.New("moderation-service unavailable")
	ErrCaseNotFound       = errors.New("moderation case not found")
	// Тикет уже закрыт решением: назначать некому и незачем.
	ErrCaseConflict   = errors.New("moderation case state conflict")
	ErrInvalidRequest = errors.New("invalid moderation request")
	ErrForbidden      = errors.New("moderation action forbidden")
)

// Case — тикет модерации для панели. Время — строки RFC 3339.
type Case struct {
	ID         uint
	EntityType string
	EntityID   uint
	AuthorID   uint
	Snapshot   string
	Status     string
	Type       string
	// ModeratorID — 0, если тикет никому не назначен.
	ModeratorID uint
	CreatedAt   string
	UpdatedAt   string
	Verdict     string
}

// ListParams — отбор тикетов. Пустое поле не фильтрует.
type ListParams struct {
	Page       int
	PageSize   int
	Status     string
	EntityType string
}

type Page struct {
	Items    []Case
	Total    int64
	Page     int
	PageSize int
}

type QueueItem struct {
	ID           uint
	EntityType   string
	EntityID     uint
	AuthorID     uint
	Snapshot     string
	ReportsCount int64
	CreatedAt    string
}

type QueuePage struct {
	Items    []QueueItem
	Total    int64
	Page     int
	PageSize int
}

func (c *Client) ListQueue(ctx context.Context, params ListParams) (QueuePage, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	res, err := c.api.ListQueue(ctx, &pb.ListCasesRequest{Page: uint32(params.Page), PageSize: uint32(params.PageSize), EntityType: params.EntityType})
	if err != nil {
		return QueuePage{}, wrapErr(err)
	}
	items := make([]QueueItem, 0, len(res.GetItems()))
	for _, item := range res.GetItems() {
		items = append(items, QueueItem{ID: uint(item.GetId()), EntityType: item.GetEntityType(), EntityID: uint(item.GetEntityId()), AuthorID: uint(item.GetAuthorId()), Snapshot: item.GetSnapshot(), ReportsCount: item.GetReportsCount(), CreatedAt: item.GetCreatedAt()})
	}
	return QueuePage{Items: items, Total: res.GetTotal(), Page: int(res.GetPage()), PageSize: int(res.GetPageSize())}, nil
}

func (c *Client) TakeQueue(ctx context.Context, id, moderatorID uint) (Case, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	res, err := c.api.TakeQueue(ctx, &pb.TakeQueueRequest{Id: uint32(id), ModeratorId: uint32(moderatorID)})
	if err != nil {
		return Case{}, wrapErr(err)
	}
	return fromProto(res), nil
}

func (c *Client) ListCases(ctx context.Context, params ListParams) (Page, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.api.ListCases(ctx, &pb.ListCasesRequest{
		Page:       uint32(params.Page),
		PageSize:   uint32(params.PageSize),
		Status:     params.Status,
		EntityType: params.EntityType,
	})
	if err != nil {
		return Page{}, wrapErr(err)
	}

	items := make([]Case, 0, len(res.GetItems()))
	for _, item := range res.GetItems() {
		items = append(items, fromProto(item))
	}
	return Page{
		Items:    items,
		Total:    res.GetTotal(),
		Page:     int(res.GetPage()),
		PageSize: int(res.GetPageSize()),
	}, nil
}

func (c *Client) GetCase(ctx context.Context, id uint) (Case, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.api.GetCase(ctx, &pb.GetCaseRequest{Id: uint32(id)})
	if err != nil {
		return Case{}, wrapErr(err)
	}
	return fromProto(res), nil
}

// AssignCase назначает тикет модератору и отдаёт его в новом состоянии.
func (c *Client) AssignCase(ctx context.Context, id, moderatorID, assignedBy uint) (Case, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	res, err := c.api.AssignCase(ctx, &pb.AssignCaseRequest{
		Id:          uint32(id),
		ModeratorId: uint32(moderatorID),
		AssignedBy:  uint32(assignedBy),
	})
	if err != nil {
		return Case{}, wrapErr(err)
	}

	return fromProto(res), nil
}

func (c *Client) ReviewCase(ctx context.Context, id, moderatorID uint, decision, verdict string) (Case, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	res, err := c.api.ReviewCase(ctx, &pb.ReviewCaseRequest{
		Id: uint32(id), ModeratorId: uint32(moderatorID), Status: decision, Verdict: verdict,
	})
	if err != nil {
		return Case{}, wrapErr(err)
	}
	return fromProto(res), nil
}

func fromProto(src *pb.Case) Case {
	if src == nil {
		return Case{}
	}
	return Case{
		ID:          uint(src.GetId()),
		EntityType:  src.GetEntityType(),
		EntityID:    uint(src.GetEntityId()),
		AuthorID:    uint(src.GetAuthorId()),
		Snapshot:    src.GetSnapshot(),
		Status:      src.GetStatus(),
		Type:        src.GetType(),
		ModeratorID: uint(src.GetModeratorId()),
		CreatedAt:   src.GetCreatedAt(),
		UpdatedAt:   src.GetUpdatedAt(),
		Verdict:     src.GetVerdict(),
	}
}

func wrapErr(err error) error {
	switch status.Code(err) {
	case codes.NotFound:
		return fmt.Errorf("%w: %s", ErrCaseNotFound, status.Convert(err).Message())
	case codes.FailedPrecondition:
		return fmt.Errorf("%w: %s", ErrCaseConflict, status.Convert(err).Message())
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", ErrInvalidRequest, status.Convert(err).Message())
	case codes.PermissionDenied:
		return fmt.Errorf("%w: %s", ErrForbidden, status.Convert(err).Message())
	case codes.Unavailable, codes.DeadlineExceeded:
		return fmt.Errorf("%w: %s", ErrServiceUnavailable, status.Convert(err).Message())
	default:
		return err
	}
}
