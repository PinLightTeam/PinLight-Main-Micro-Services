package app

import (
	pnlprofile "github.com/PinLightTeam/pnl-pkg/grpcclients/profile"
	pnldbtx "github.com/PinLightTeam/pnl-pkg/infrastructure/database/txmanager"
	pnls3 "github.com/PinLightTeam/pnl-pkg/media/s3"
	pnlproducer "github.com/PinLightTeam/pnl-pkg/transport/kafka/producer"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/app/use_cases/attraction"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/app/use_cases/attraction_admin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/app/use_cases/category"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/app/use_cases/group"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/app/use_cases/mark_action"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/app/use_cases/mark_admin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/app/use_cases/mark_interaction"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/app/use_cases/mark_stat"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/app/use_cases/personal"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/config"
	attractionsrv "github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/attraction"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark"
	category2 "github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark/category"
	personalsrv "github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/personal"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/infrastructure/asyncstorage"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/infrastructure/persistence/postgres"
	grpcattractionadmin "github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/transport/grpc/attractionadmin"
	grpccategory "github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/transport/grpc/categoryadmin"
	grpcmarkadmin "github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/transport/grpc/markadmin"
	grpcstat "github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/transport/grpc/stats"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/transport/socket"
)

type Container struct {
	DB *gorm.DB

	// Сокет

	Socket                  *socket.SocketServer
	MarkUseCases            *mark_action.Application
	MarkInteractionUseCases *mark_interaction.Application
	CategoryUseCases        *category.Application
	GroupUseCases           *group.Application
	PersonalUseCases        *personal.Application
	AttractionUseCases      *attraction.Application
	AttractionAdminUseCases *attraction_admin.Application
	MarkAdminUseCases       *mark_admin.Application

	// grpc
	MarkStatServer        *grpcstat.Handler
	CategoryAdminServer   *grpccategory.Handler
	MarkAdminServer       *grpcmarkadmin.Handler
	AttractionAdminServer *grpcattractionadmin.Handler
	Logger                *zap.Logger

	// UploadPool — фоновая загрузка фото в S3. Должен быть в runner, чтобы при
	// остановке сервиса очередь успела долиться.
	UploadPool *asyncstorage.Storage
}

func MustContainer(cfg *config.Config, db *gorm.DB, log *zap.Logger) *Container {
	// Создание вспомогательных компонентов
	// imageValidator := mediavalidator.NewPhotoValidator()
	s3Store, err := pnls3.NewS3Storage(cfg.Storage, log)
	if err != nil {
		log.Error("Failed to initialize s3 storage", zap.Error(err))
		panic(err)
	}
	// ВРЕМЕННО: запись фото в S3 вынесена из запроса в пул воркеров.
	// Чтобы вернуть синхронную загрузку, передай в сервисы s3Store.
	uploadPool := asyncstorage.New(s3Store, asyncstorage.Config{}, log)
	var store pnls3.Storage = uploadPool

	// Kafka producer (только если включен).
	// eventPublisher остаётся nil-интерфейсом, если Kafka выключена —
	// use case это допускает и просто не публикует событие.
	var p *pnlproducer.Producer
	var eventPublisher mark_action.EventPublisher
	if cfg.Kafka.Enabled {
		p = pnlproducer.New(
			pnlproducer.DefaultConfig().WithBrokers(cfg.Kafka.Brokers[0]).WithTopic(cfg.Kafka.ProducerTopic),
			pnlproducer.WithLogger(log),
		)

		eventPublisher = p
		log.Info("Kafka producer initialized", zap.String("topic", cfg.Kafka.ProducerTopic))
	} else {
		log.Info("Kafka producer disabled")
	}

	log.Debug("kafka producer initialized", zap.Any("topic", p))

	profileGrpcHandler, err := pnlprofile.NewClient(&pnlprofile.Config{
		Address: cfg.Profile.Address,
		Timeout: cfg.Profile.Timeout,
	})
	if err != nil {
		log.Fatal("Profile client initialization failed", zap.Error(err))
	}

	// Транзакции
	manager := pnldbtx.NewTxManager(db)

	// Создание доменных репозиториев
	statRepo := postgres.NewPgMarkStatRepository(db, log)
	markRepo := postgres.NewMarkRepositoryV2(db, log)
	categoryRepo := postgres.NewCategoryRepository(db, log)
	markAdminRepo := postgres.NewMarkAdminRepository(db, log)
	interactRepo := postgres.NewPgLikeRepository(db, log)
	groupRepo := postgres.NewPgGroupRepository(db, log)
	personalRepo := postgres.NewPgPersonalMarkRepository(db, log)
	revisionRepo := postgres.NewPgRevisionRepository(db, log)
	attractionRepo := postgres.NewPgAttractionRepostiroty(db, log)
	attractionAdminRepo := postgres.NewAttractionAdminRepository(db, log)

	// Создание доменных сервисов
	statService := mark.NewStatService(statRepo, log)
	markService := mark.NewService(markRepo, categoryRepo, store, log)
	categoryService := category2.NewService(categoryRepo)
	accrualService := mark.NewAccrualService(markRepo, interactRepo, log)
	groupSrv := personalsrv.NewGroupService(groupRepo, revisionRepo, manager, log)
	personalSrv := personalsrv.NewService(personalRepo, groupRepo, revisionRepo, manager, store, log)
	revisionSrv := personalsrv.NewRevisionService(revisionRepo, log)
	attractionSrv := attractionsrv.NewService(attractionRepo, log)
	// USE CASE
	markUseCases := &mark_action.Application{
		CreateMark:  mark_action.NewCreateMarkHandler(markService, eventPublisher, log),
		GetMark:     mark_action.NewMarkGetterHandler(markService, log),
		GetDetail:   mark_action.NewDetailMarkHandler(markService, profileGrpcHandler, log),
		DeleteMark:  mark_action.NewRemoverMarkHandler(markService, log),
		GetUserMark: mark_action.NewUserMarkGetterHandler(markService, log),
		UpdateMark:  mark_action.NewUpdateMarkHandler(markService, log),
		RandomMark:  mark_action.NewRandomMarkHandler(markService, log),
	}

	markStatUseCases := &mark_stat.Application{
		GetCategories:    mark_stat.NewMarkStatCategoryHandler(statService, log),
		GetMonthActivity: mark_stat.NewMarkMonthHandler(statService, log),
		GetHeatMap:       mark_stat.NewMarkHeatMapHandler(statService, log),
		GetMarkCount:     mark_stat.NewMarkCountHandler(statService, log),
		GetLikes:         mark_stat.NewLikesReceivedHandler(statService, log),
		GetShares:        mark_stat.NewSharesReceivedHandler(statService, log),
	}

	markAccrualCases := &mark_interaction.Application{
		CreateShare: mark_interaction.NewShareCreatorHandler(accrualService, log),
		LikeMark:    mark_interaction.NewLikeMarkHandler(accrualService, log),
		UnlikeMark:  mark_interaction.NewUnlikeMarkHandler(accrualService, log),
		GetStat:     mark_interaction.NewGetStatHandler(accrualService, log),
	}

	groupCases := &group.Application{
		Create: group.NewCreateGroupHandler(groupSrv, log),
		Get:    group.NewGetGroupHandler(groupSrv, log),
		List:   group.NewListGroupHandler(groupSrv, log),
		Update: group.NewUpdateGroupHandler(groupSrv, log),
		Delete: group.NewDeleteGroupHandler(groupSrv, log),
	}

	categoryUseCases := &category.Application{
		Create: category.NewCreateCategoryCommand(categoryService, log),
		Get:    category.NewGetterCategoryHandler(categoryService, log),

		ListAll: category.NewListAllCategoriesHandler(categoryService, log),
		GetByID: category.NewGetCategoryHandler(categoryService, log),
		Update:  category.NewUpdateCategoryHandler(categoryService, log),
		Delete:  category.NewDeleteCategoryHandler(categoryService, log),
	}

	personalUseCases := &personal.Application{
		Create: personal.NewCreatePersonalHandler(personalSrv, log),
		Get:    personal.NewGetPersonalHandler(personalSrv, log),
		Update: personal.NewUpdatePersonalHandler(personalSrv, log),
		Delete: personal.NewDeletePersonalHandler(personalSrv, log),
		Sync: personal.NewSyncMarkHandler(
			revisionSrv, log,
			personal.NewChangeSource(personalSrv, personal.ToSyncMarkDTO),
			personal.NewChangeSource(groupSrv, personal.ToSyncGroupDTO),
		),
	}
	attractionUseCases := &attraction.Application{
		Create:     attraction.NewCreateAttractionHandler(attractionSrv, log),
		ListByCity: attraction.NewListByCityHandler(attractionSrv, log),
		Get:        attraction.NewGetAttractionHandler(attractionSrv, log),
		Update:     attraction.NewUpdateAttractionHandler(attractionSrv, log),
		Delete:     attraction.NewDeleteAttractionHandler(attractionSrv, log),
	}
	// Сокеты
	socketServer := socket.New(socket.Deps{MarkUseCases: markUseCases, Logger: log})

	// grpc
	markStatGrpc := grpcstat.NewHandler(markStatUseCases, log)

	// Просмотр меток из админ-панели: только чтение.
	markAdminCases := &mark_admin.Application{
		List: mark_admin.NewListMarksHandler(markAdminRepo, log),
		Get:  mark_admin.NewGetMarkHandler(markAdminRepo, log),
		Edit: mark_admin.NewEditHandler(markAdminRepo),

		SetHidden: mark_admin.NewSetHiddenHandler(markAdminRepo, log),
		Delete:    mark_admin.NewDeleteHandler(markAdminRepo, log),
		Restore:   mark_admin.NewRestoreHandler(markAdminRepo, log),
	}

	// Справочник достопримечательностей в панели: пока только чтение.
	// Список идёт через отдельный репозиторий (страница со счётчиком
	// слайдов), а карточка — через доменный репозиторий: он уже умеет
	// отдавать объект в любом статусе, включая черновик.
	// Чтение — через свой репозиторий (страница со счётчиком слайдов)
	// и доменный репозиторий для карточки: он отдаёт объект в любом
	// статусе, включая черновик. Запись — через доменный сервис: там уже
	// лежат проверки slug, координат, позиций слайдов и типов блоков.
	attractionAdminCases := &attraction_admin.Application{
		List:   attraction_admin.NewListAttractionsHandler(attractionAdminRepo, log),
		Get:    attraction_admin.NewGetAttractionHandler(attractionRepo, log),
		Create: attraction_admin.NewCreateHandler(attractionSrv, log),
		Update: attraction_admin.NewUpdateHandler(attractionSrv, log),
		Delete: attraction_admin.NewDeleteHandler(attractionSrv, log),
	}

	// добавление
	return &Container{
		DB: db,

		Socket: socketServer,

		MarkUseCases:            markUseCases,
		MarkStatServer:          markStatGrpc,
		CategoryAdminServer:     grpccategory.NewHandler(categoryUseCases, log),
		MarkAdminServer:         grpcmarkadmin.NewHandler(markAdminCases, log),
		MarkAdminUseCases:       markAdminCases,
		MarkInteractionUseCases: markAccrualCases,
		CategoryUseCases:        categoryUseCases,
		GroupUseCases:           groupCases,
		PersonalUseCases:        personalUseCases,
		AttractionUseCases:      attractionUseCases,
		AttractionAdminUseCases: attractionAdminCases,
		AttractionAdminServer:   grpcattractionadmin.NewHandler(attractionAdminCases, log),

		Logger: log,

		UploadPool: uploadPool,
	}
}
