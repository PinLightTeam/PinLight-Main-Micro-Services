package attractionadmin

import (
	"context"
	"testing"

	pnlerror "github.com/PinLightTeam/pnl-pkg/errors"
	pnltypes "github.com/PinLightTeam/pnl-pkg/types"
	pnlmarkadmin "github.com/PinLightTeam/pnl-proto/pkg/pb/markadmin"
	"github.com/google/uuid"
	"github.com/paulmach/orb"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/app/use_cases/attraction_admin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/attraction"
)

// fakeWriter подменяет доменный сервис: запоминает, что до него доехало.
type fakeWriter struct {
	gotCreate attraction.CreateAttractionParams
	gotUpdate attraction.UpdateAttractionParams
	gotDelete uuid.UUID
	called    bool

	obj attraction.Model
	err error
}

func (f *fakeWriter) Create(
	_ context.Context,
	params attraction.CreateAttractionParams,
) (attraction.Model, error) {
	f.gotCreate, f.called = params, true
	if f.err != nil {
		return attraction.Model{}, f.err
	}
	return f.obj, nil
}

func (f *fakeWriter) Update(
	_ context.Context,
	params attraction.UpdateAttractionParams,
) (attraction.Model, error) {
	f.gotUpdate, f.called = params, true
	if f.err != nil {
		return attraction.Model{}, f.err
	}
	return f.obj, nil
}

func (f *fakeWriter) Delete(_ context.Context, id uuid.UUID) error {
	f.gotDelete, f.called = id, true
	return f.err
}

func writeClient(t *testing.T, w *fakeWriter) pnlmarkadmin.AttractionAdminServiceClient {
	t.Helper()
	log := zap.NewNop()
	return dial(t, NewHandler(&attraction_admin.Application{
		Create: attraction_admin.NewCreateHandler(w, log),
		Update: attraction_admin.NewUpdateHandler(w, log),
		Delete: attraction_admin.NewDeleteHandler(w, log),
	}, log))
}

func TestCreateAttraction(t *testing.T) {
	id := uuid.New()
	writer := &fakeWriter{obj: attraction.Model{
		ID: id, Slug: "new-place", Name: "Новое место",
		Status: attraction.StatusDraft,
		Geom:   pnltypes.Point{Point: orb.Point{30.0, 60.0}},
	}}
	client := writeClient(t, writer)

	t.Run("поля и слайды доезжают до доменного сервиса", func(t *testing.T) {
		_, err := client.CreateAttraction(ctx(t), &pnlmarkadmin.CreateAttractionRequest{
			Slug: "new-place", Name: "Новое место", City: "Сургут", Category: "Парки",
			Publish:  true,
			Latitude: 61.25, Longitude: 73.4,
			Slides: []*pnlmarkadmin.SlideInput{{
				Position: 0, DurationMs: 5000,
				Blocks: []*pnlmarkadmin.SlideBlockInput{{
					Position: 0, BlockType: "static",
					Content: `{"text":"Привет"}`,
				}},
			}},
		})
		if err != nil {
			t.Fatalf("вызов: %v", err)
		}

		got := writer.gotCreate
		if got.Slug != "new-place" || got.City != "Сургут" || !got.Publish {
			t.Errorf("параметры = %+v", got)
		}
		// Широта и долгота не должны перепутаться по дороге.
		if got.Geom.Lat() != 61.25 || got.Geom.Lon() != 73.4 {
			t.Errorf("координаты = %v,%v, ждали 61.25,73.4", got.Geom.Lat(), got.Geom.Lon())
		}
		if len(got.Slides) != 1 || got.Slides[0].Duration != 5000 {
			t.Fatalf("слайды = %+v", got.Slides)
		}
		blocks := got.Slides[0].Blocks
		if len(blocks) != 1 || blocks[0].BlockType != "static" {
			t.Fatalf("блоки = %+v", blocks)
		}
		// JSON должен быть разобран в карту, а не доехать строкой.
		if blocks[0].Content["text"] != "Привет" {
			t.Errorf("content = %+v", blocks[0].Content)
		}
	})

	t.Run("негодный JSON в блоке — InvalidArgument", func(t *testing.T) {
		writer.called = false

		_, err := client.CreateAttraction(ctx(t), &pnlmarkadmin.CreateAttractionRequest{
			Slug: "x", Name: "x", City: "x", Category: "x",
			Slides: []*pnlmarkadmin.SlideInput{{
				Position: 0, DurationMs: 1000,
				Blocks: []*pnlmarkadmin.SlideBlockInput{{Content: `{сломано`}},
			}},
		})
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("код = %s, ждали InvalidArgument", status.Code(err))
		}
		if writer.called {
			t.Error("до сервиса негодный JSON доходить не должен")
		}
	})

	t.Run("занятый slug — AlreadyExists", func(t *testing.T) {
		writer.err = attraction.ErrAlreadyExist("new-place")
		t.Cleanup(func() { writer.err = nil })

		_, err := client.CreateAttraction(ctx(t), &pnlmarkadmin.CreateAttractionRequest{
			Slug: "new-place", Name: "x", City: "x", Category: "x",
		})
		if status.Code(err) != codes.AlreadyExists {
			t.Fatalf("код = %s, ждали AlreadyExists", status.Code(err))
		}
	})
}

func TestUpdateAttraction(t *testing.T) {
	id := uuid.New()
	writer := &fakeWriter{obj: attraction.Model{
		ID: id, Slug: "place", Name: "Место",
		Status: attraction.StatusPublished,
		Geom:   pnltypes.Point{Point: orb.Point{30.0, 60.0}},
	}}
	client := writeClient(t, writer)

	t.Run("не присланные поля остаются nil", func(t *testing.T) {
		name := "Другое имя"
		_, err := client.UpdateAttraction(ctx(t), &pnlmarkadmin.UpdateAttractionRequest{
			Id: id.String(), Name: &name,
		})
		if err != nil {
			t.Fatalf("вызов: %v", err)
		}

		got := writer.gotUpdate
		if got.Name == nil || *got.Name != name {
			t.Errorf("name = %v", got.Name)
		}
		// Остальное не присылали — сервис не должен их затирать.
		if got.Slug != nil || got.City != nil || got.Status != nil || got.Geom != nil {
			t.Errorf("ждали nil у неприсланных полей, получили %+v", got)
		}
		// Слайды не трогали: replace_slides=false.
		if got.Slides != nil {
			t.Error("слайды не просили заменять — Slides должен быть nil")
		}
	})

	t.Run("replaceSlides=true с пустым списком удаляет все слайды", func(t *testing.T) {
		_, err := client.UpdateAttraction(ctx(t), &pnlmarkadmin.UpdateAttractionRequest{
			Id: id.String(), ReplaceSlides: true,
		})
		if err != nil {
			t.Fatalf("вызов: %v", err)
		}
		if writer.gotUpdate.Slides == nil {
			t.Fatal("ждали непустой указатель на пустой срез")
		}
		if len(*writer.gotUpdate.Slides) != 0 {
			t.Errorf("слайдов %d, ждали 0", len(*writer.gotUpdate.Slides))
		}
	})

	t.Run("одна координата из двух отвергается", func(t *testing.T) {
		lat := 61.25
		_, err := client.UpdateAttraction(ctx(t), &pnlmarkadmin.UpdateAttractionRequest{
			Id: id.String(), Latitude: &lat,
		})
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("код = %s, ждали InvalidArgument", status.Code(err))
		}
	})

	t.Run("пара координат проходит", func(t *testing.T) {
		lat, lon := 61.25, 73.4
		_, err := client.UpdateAttraction(ctx(t), &pnlmarkadmin.UpdateAttractionRequest{
			Id: id.String(), Latitude: &lat, Longitude: &lon,
		})
		if err != nil {
			t.Fatalf("вызов: %v", err)
		}
		geom := writer.gotUpdate.Geom
		if geom == nil || geom.Lat() != lat || geom.Lon() != lon {
			t.Errorf("координаты = %+v", geom)
		}
	})

	t.Run("отсутствующий объект — NotFound", func(t *testing.T) {
		writer.err = pnlerror.NewNotFoundErrorByID("attraction", id)
		t.Cleanup(func() { writer.err = nil })

		name := "x"
		_, err := client.UpdateAttraction(ctx(t), &pnlmarkadmin.UpdateAttractionRequest{
			Id: id.String(), Name: &name,
		})
		if status.Code(err) != codes.NotFound {
			t.Fatalf("код = %s, ждали NotFound", status.Code(err))
		}
	})
}

func TestDeleteAttraction(t *testing.T) {
	id := uuid.New()
	writer := &fakeWriter{}
	client := writeClient(t, writer)

	t.Run("id доезжает до сервиса", func(t *testing.T) {
		res, err := client.DeleteAttraction(ctx(t), &pnlmarkadmin.DeleteAttractionRequest{Id: id.String()})
		if err != nil {
			t.Fatalf("вызов: %v", err)
		}
		if !res.GetDeleted() {
			t.Error("deleted = false")
		}
		if writer.gotDelete != id {
			t.Errorf("сервис получил %s, ждали %s", writer.gotDelete, id)
		}
	})

	t.Run("негодный uuid не доходит до сервиса", func(t *testing.T) {
		writer.gotDelete, writer.called = uuid.Nil, false

		_, err := client.DeleteAttraction(ctx(t), &pnlmarkadmin.DeleteAttractionRequest{Id: "не-uuid"})
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("код = %s, ждали InvalidArgument", status.Code(err))
		}
		if writer.called {
			t.Error("сервис не должен вызываться при негодном id")
		}
	})
}
