package attractionadmin

import (
	"context"
	"net"
	"testing"
	"time"

	pnlerror "github.com/PinLightTeam/pnl-pkg/errors"
	pnltypes "github.com/PinLightTeam/pnl-pkg/types"
	pnlmarkadmin "github.com/PinLightTeam/pnl-proto/pkg/pb/markadmin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/app/use_cases/attraction_admin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/attraction"

	"github.com/paulmach/orb"
)

// fakeReader — источник страниц вместо базы. Запоминает фильтр, чтобы
// проверить, что транспорт донёс до сценария именно то, что прислал клиент.
type fakeReader struct {
	gotFilter attraction.AdminFilter
	gotSort   attraction.AdminSort
	gotPage   int
	gotSize   int

	rows  []*attraction.AdminAttraction
	total int64
	err   error
}

func (f *fakeReader) ListForAdmin(
	_ context.Context,
	filter attraction.AdminFilter,
	sort attraction.AdminSort,
	page, pageSize int,
) ([]*attraction.AdminAttraction, int64, error) {
	f.gotFilter, f.gotSort, f.gotPage, f.gotSize = filter, sort, page, pageSize
	if f.err != nil {
		return nil, 0, f.err
	}
	return f.rows, f.total, nil
}

// fakeGetter — карточка объекта.
type fakeGetter struct {
	gotID uuid.UUID
	obj   attraction.Model
	err   error
}

func (f *fakeGetter) GetByID(_ context.Context, id uuid.UUID) (attraction.Model, error) {
	f.gotID = id
	if f.err != nil {
		return attraction.Model{}, f.err
	}
	return f.obj, nil
}

// dial поднимает настоящий gRPC поверх bufconn: так проверяется и сериализация
// optional-полей, которую подмена интерфейса обошла бы стороной.
func dial(t *testing.T, h *Handler) pnlmarkadmin.AttractionAdminServiceClient {
	t.Helper()

	lis := bufconn.Listen(1024 * 1024)
	srv := grpc.NewServer()
	pnlmarkadmin.RegisterAttractionAdminServiceServer(srv, h)

	go func() {
		if err := srv.Serve(lis); err != nil {
			return
		}
	}()

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("соединение: %v", err)
	}

	t.Cleanup(func() {
		_ = conn.Close()
		srv.Stop()
	})

	return pnlmarkadmin.NewAttractionAdminServiceClient(conn)
}

func ctx(t *testing.T) context.Context {
	c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return c
}

func TestListAttractions(t *testing.T) {
	id := uuid.New()
	created := time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC)

	reader := &fakeReader{
		total: 1,
		rows: []*attraction.AdminAttraction{
			{
				Model: attraction.Model{
					ID:        id,
					Slug:      "winter-palace",
					Name:      "Зимний дворец",
					City:      "Санкт-Петербург",
					Category:  "Музей",
					Status:    attraction.StatusPublished,
					Geom:      pnltypes.Point{Point: orb.Point{30.3146, 59.9398}},
					CreatedAt: created,
					UpdatedAt: created,
				},
				SlidesCount: 4,
			},
		},
	}

	log := zap.NewNop()
	client := dial(t, NewHandler(&attraction_admin.Application{
		List: attraction_admin.NewListAttractionsHandler(reader, log),
	}, log))

	t.Run("поля доезжают до клиента целиком", func(t *testing.T) {
		res, err := client.ListAttractions(ctx(t), &pnlmarkadmin.ListAttractionsRequest{Page: 1, PageSize: 20})
		if err != nil {
			t.Fatalf("вызов: %v", err)
		}
		if len(res.GetItems()) != 1 {
			t.Fatalf("строк %d, ждали 1", len(res.GetItems()))
		}

		got := res.GetItems()[0]
		if got.GetId() != id.String() {
			t.Errorf("id = %q, ждали %q", got.GetId(), id)
		}
		if got.GetName() != "Зимний дворец" {
			t.Errorf("name = %q", got.GetName())
		}
		if got.GetStatus() != "published" {
			t.Errorf("status = %q", got.GetStatus())
		}
		if got.GetSlidesCount() != 4 {
			t.Errorf("slidesCount = %d, ждали 4", got.GetSlidesCount())
		}
		// Широта и долгота не должны перепутаться по дороге.
		if got.GetLatitude() != 59.9398 || got.GetLongitude() != 30.3146 {
			t.Errorf("координаты = %v,%v", got.GetLatitude(), got.GetLongitude())
		}
		if got.GetCreatedAt() != "2026-09-01T10:00:00Z" {
			t.Errorf("createdAt = %q", got.GetCreatedAt())
		}
		if res.GetTotal() != 1 {
			t.Errorf("total = %d", res.GetTotal())
		}
	})

	t.Run("фильтры доезжают до сценария", func(t *testing.T) {
		search, city, category, st := "двор", "Санкт-Петербург", "Музей", "draft"
		sortBy, desc := "slides", true

		_, err := client.ListAttractions(ctx(t), &pnlmarkadmin.ListAttractionsRequest{
			Page: 2, PageSize: 10,
			Search: &search, City: &city, Category: &category, Status: &st,
			SortBy: &sortBy, SortDesc: &desc,
		})
		if err != nil {
			t.Fatalf("вызов: %v", err)
		}

		if reader.gotFilter.Search != "двор" || reader.gotFilter.City != city {
			t.Errorf("фильтр = %+v", reader.gotFilter)
		}
		if reader.gotFilter.Status != attraction.StatusDraft {
			t.Errorf("статус = %q", reader.gotFilter.Status)
		}
		if reader.gotSort.Field != "slides" || !reader.gotSort.Desc {
			t.Errorf("сортировка = %+v", reader.gotSort)
		}
		if reader.gotPage != 2 || reader.gotSize != 10 {
			t.Errorf("страница = %d/%d", reader.gotPage, reader.gotSize)
		}
	})

	t.Run("не присланные фильтры остаются пустыми", func(t *testing.T) {
		_, err := client.ListAttractions(ctx(t), &pnlmarkadmin.ListAttractionsRequest{Page: 1, PageSize: 20})
		if err != nil {
			t.Fatalf("вызов: %v", err)
		}
		if reader.gotFilter.Search != "" || reader.gotFilter.City != "" || reader.gotFilter.Status != "" {
			t.Errorf("ждали пустой фильтр, получили %+v", reader.gotFilter)
		}
	})

	t.Run("негодный статус — InvalidArgument, а не Internal", func(t *testing.T) {
		bad := "deleted"
		_, err := client.ListAttractions(ctx(t), &pnlmarkadmin.ListAttractionsRequest{
			Page: 1, PageSize: 20, Status: &bad,
		})
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("код = %s, ждали InvalidArgument", status.Code(err))
		}
	})

	t.Run("неизвестное поле сортировки — InvalidArgument", func(t *testing.T) {
		bad := "; DROP TABLE attractions"
		reader.err = attraction.ErrUnknownSortField(bad)
		t.Cleanup(func() { reader.err = nil })

		_, err := client.ListAttractions(ctx(t), &pnlmarkadmin.ListAttractionsRequest{
			Page: 1, PageSize: 20, SortBy: &bad,
		})
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("код = %s, ждали InvalidArgument", status.Code(err))
		}
	})
}

func TestGetAttraction(t *testing.T) {
	id := uuid.New()
	log := zap.NewNop()

	getter := &fakeGetter{
		obj: attraction.Model{
			ID:     id,
			Slug:   "isaac",
			Name:   "Исаакиевский собор",
			Status: attraction.StatusDraft,
			Geom:   pnltypes.Point{Point: orb.Point{30.3061, 59.9342}},
			// Два слайда: число должно посчитаться из связи.
			Slides: []attraction.Slide{{Position: 0, DurationMs: 5000}, {Position: 1, DurationMs: 7000}},
		},
	}

	client := dial(t, NewHandler(&attraction_admin.Application{
		Get: attraction_admin.NewGetAttractionHandler(getter, log),
	}, log))

	t.Run("черновик отдаётся, число слайдов считается", func(t *testing.T) {
		got, err := client.GetAttraction(ctx(t), &pnlmarkadmin.GetAttractionRequest{Id: id.String()})
		if err != nil {
			t.Fatalf("вызов: %v", err)
		}
		if getter.gotID != id {
			t.Errorf("сценарий получил id %s, ждали %s", getter.gotID, id)
		}
		if got.GetAttraction().GetStatus() != "draft" {
			t.Errorf("status = %q — черновик должен быть доступен панели",
				got.GetAttraction().GetStatus())
		}
		if got.GetAttraction().GetSlidesCount() != 2 {
			t.Errorf("slidesCount = %d, ждали 2", got.GetAttraction().GetSlidesCount())
		}
		// Слайды должны приехать вместе с карточкой, а не только их число.
		if len(got.GetSlides()) != 2 {
			t.Errorf("слайдов в карточке %d, ждали 2", len(got.GetSlides()))
		}
	})

	t.Run("негодный uuid не доходит до сценария", func(t *testing.T) {
		getter.gotID = uuid.Nil

		_, err := client.GetAttraction(ctx(t), &pnlmarkadmin.GetAttractionRequest{Id: "не-uuid"})
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("код = %s, ждали InvalidArgument", status.Code(err))
		}
		if getter.gotID != uuid.Nil {
			t.Error("сценарий не должен вызываться при негодном id")
		}
	})

	t.Run("отсутствующий объект — NotFound", func(t *testing.T) {
		getter.err = pnlerror.NewNotFoundErrorByID("attraction", id)
		t.Cleanup(func() { getter.err = nil })

		_, err := client.GetAttraction(ctx(t), &pnlmarkadmin.GetAttractionRequest{Id: id.String()})
		if status.Code(err) != codes.NotFound {
			t.Fatalf("код = %s, ждали NotFound", status.Code(err))
		}
	})
}
