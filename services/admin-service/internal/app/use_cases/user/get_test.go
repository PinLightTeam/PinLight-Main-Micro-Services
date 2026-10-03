package user

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/user"
	"go.uber.org/zap"
)

// fakeAuth ждёт на барьере, пока стартуют все три вызова: последовательное выполнение повиснет.
type fakeAuth struct {
	barrier    *sync.WaitGroup
	userErr    error
	bans       map[int64]user.Ban
	sessionsCt context.Context
}

func (f *fakeAuth) arrive(ctx context.Context) error {
	f.barrier.Done()
	done := make(chan struct{})
	go func() { f.barrier.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Second):
		return errors.New("calls are not parallel")
	}
}

func (f *fakeAuth) GetUser(ctx context.Context, id int64) (user.User, error) {
	if f.userErr != nil {
		f.barrier.Done()
		return user.User{}, f.userErr
	}
	if err := f.arrive(ctx); err != nil {
		return user.User{}, err
	}
	return user.User{ID: id, Username: "neo"}, nil
}

func (f *fakeAuth) ActiveBans(ctx context.Context, _ []int64) (map[int64]user.Ban, error) {
	if err := f.arrive(ctx); err != nil {
		return nil, err
	}
	return f.bans, nil
}

func (f *fakeAuth) ListSessions(ctx context.Context, _ int64) ([]user.Session, error) {
	f.sessionsCt = ctx
	if err := f.arrive(ctx); err != nil {
		return nil, err
	}
	return []user.Session{{ID: "s1"}}, nil
}

func newFake(bans map[int64]user.Ban, userErr error) *fakeAuth {
	wg := &sync.WaitGroup{}
	wg.Add(3)
	return &fakeAuth{barrier: wg, bans: bans, userErr: userErr}
}

func TestGetUser_ParallelAndAttachesBan(t *testing.T) {
	f := newFake(map[int64]user.Ban{7: {ID: 1, UserID: 7, Reason: "spam"}}, nil)
	h := NewGetUserHandler(f, f, f, zap.NewNop())

	res, err := h.Handle(context.Background(), GetUserQuery{UserID: 7})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.User.ID != 7 || res.Ban == nil || res.Ban.Reason != "spam" || len(res.Sessions) != 1 {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestGetUser_NoBan(t *testing.T) {
	f := newFake(map[int64]user.Ban{}, nil)
	h := NewGetUserHandler(f, f, f, zap.NewNop())

	res, err := h.Handle(context.Background(), GetUserQuery{UserID: 7})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Ban != nil {
		t.Fatalf("expected no ban, got %+v", res.Ban)
	}
}

func TestGetUser_ErrorCancelsSiblings(t *testing.T) {
	notFound := user.ErrUserNotFound(7)
	f := newFake(nil, notFound)
	h := NewGetUserHandler(f, f, f, zap.NewNop())

	_, err := h.Handle(context.Background(), GetUserQuery{UserID: 7})
	if !errors.Is(err, notFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	if f.sessionsCt != nil && f.sessionsCt.Err() == nil {
		t.Fatal("sibling context must be cancelled")
	}
}
