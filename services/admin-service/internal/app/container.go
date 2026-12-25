package app

import (
	"context"

	pnlcommentadminclient "github.com/PinLightTeam/pnl-pkg/grpcclients/commentadmin"
	pnlmarkadminclient "github.com/PinLightTeam/pnl-pkg/grpcclients/markadmin"
	pnlmoderationadminclient "github.com/PinLightTeam/pnl-pkg/grpcclients/moderationadmin"
	pnlnotificationadminclient "github.com/PinLightTeam/pnl-pkg/grpcclients/notificationadmin"
	pnlprofileclient "github.com/PinLightTeam/pnl-pkg/grpcclients/profile"
	pnlprogressclient "github.com/PinLightTeam/pnl-pkg/grpcclients/progress"
	pnlmarkclient "github.com/PinLightTeam/pnl-pkg/grpcclients/stats/mark"
	pnluserclient "github.com/PinLightTeam/pnl-pkg/grpcclients/user"
	pnldatabase "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	pnltxmanager "github.com/PinLightTeam/pnl-pkg/infrastructure/database/txmanager"
	pnlstorage "github.com/PinLightTeam/pnl-pkg/media/s3"
	pnlrbac "github.com/PinLightTeam/pnl-pkg/rbac"
	pnlproducer "github.com/PinLightTeam/pnl-pkg/transport/kafka/producer"
	attractioncases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/attraction"
	categorycases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/category"
	commentcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/comment"
	integrationcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/integration"
	markcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/mark"
	mecases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/me"
	moderationcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/moderation"
	postcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/post"
	pushcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/push"
	usercases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/user"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/config"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/crypto"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/grpc/auth"
	grpccommentadmin "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/grpc/commentadmin"
	grpcmarkadmin "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/grpc/markadmin"
	grpcmoderationadmin "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/grpc/moderationadmin"
	grpcnotificationadmin "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/grpc/notificationadmin"
	grpcprofile "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/grpc/profile"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/grpc/stats"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/outbox"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/persistence/postgres"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/scheduler"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/permission"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Container struct {
	UserCases       *usercases.Application
	CategoryCases   *categorycases.Application
	MarkCases       *markcases.Application
	CommentCases    *commentcases.Application
	ModerationCases *moderationcases.Application
	AttractionCases *attractioncases.Application
	PushCases       *pushcases.Application
	PostCases       *postcases.Application
	// OutboxRelay — фоновая отправка событий постов в Kafka. nil, если
	// раздела постов нет или шина выключена.
	OutboxRelay *outbox.Relay
	// PostScheduler — публикация запланированных постов. nil без раздела постов.
	PostScheduler *scheduler.Scheduler
	// IntegrationCases — токен бота и канал. nil без базы или ключа шифрования.
	IntegrationCases *integrationcases.Application
	Me               *mecases.Handler
	Logger           *zap.Logger
	// Monitoring — адреса Prometheus и Loki: прокси без своей логики,
	// поэтому в контейнер попадает конфиг, а не use case.
	Monitoring config.Monitoring

	Auth *auth.Client

	users      *pnluserclient.Client
	marks      *pnlmarkclient.Client
	progress   *pnlprogressclient.Client
	categories *pnlmarkadminclient.Client
	comments   *pnlcommentadminclient.Client
	moderation *pnlmoderationadminclient.Client
	pushes     *pnlnotificationadminclient.Client
	profiles   *pnlprofileclient.Client
	db         *gorm.DB
	cancel     context.CancelFunc
}

func NewContainer(cfg *config.Config, logger *zap.Logger) (*Container, error) {
	authClient, err := auth.NewClient(auth.Config{
		Address: cfg.Auth.Address,
		Timeout: cfg.Auth.Timeout,
	})
	if err != nil {
		return nil, err
	}

	// UserService живёт в том же процессе auth-бэкенда; через него объявляем свои права.
	users, err := pnluserclient.NewClient(&pnluserclient.Config{
		Address: cfg.Auth.Address,
		Timeout: cfg.Auth.Timeout,
	})
	if err != nil {
		_ = authClient.Close()
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	pnlrbac.RegisterInBackground(ctx, users, permission.Service, permission.All, logger)

	// Источники статистики необязательные: пустой адрес или недоступный
	// сервис гасят блок цифр, но карточка и модерация продолжают работать.
	var (
		marksClient    *pnlmarkclient.Client
		progressClient *pnlprogressclient.Client
		marksPort      usercases.MarkStatsProvider
		progressPort   usercases.ProgressProvider
	)

	if addr := cfg.MarkStats.Address; addr != "" {
		marksClient, err = pnlmarkclient.NewClient(pnlmarkclient.Config{
			Address: addr,
			Timeout: cfg.MarkStats.Timeout,
		})
		if err != nil {
			logger.Warn("mark stats client unavailable, card stats disabled", zap.Error(err))
		} else {
			marksPort = stats.NewMarks(marksClient)
		}
	}

	if addr := cfg.Gamification.Address; addr != "" {
		progressClient, err = pnlprogressclient.NewClient(&pnlprogressclient.Config{
			Address: addr,
			Timeout: cfg.Gamification.Timeout,
		})
		if err != nil {
			logger.Warn("progress client unavailable, level block disabled", zap.Error(err))
		} else {
			progressPort = stats.NewProgress(progressClient)
		}
	}

	// Категории и метки: источник обязательный, но пустой адрес не роняет
	// сервис — разделы просто ответят 503, а пользователи продолжат работать.
	var (
		categoriesClient *pnlmarkadminclient.Client
		categoryCases    *categorycases.Application
		markCases        *markcases.Application
		attractionCases  *attractioncases.Application
	)
	if addr := cfg.MarkAdmin.Address; addr != "" {
		categoriesClient, err = pnlmarkadminclient.NewClient(pnlmarkadminclient.Config{
			Address: addr,
			Timeout: cfg.MarkAdmin.Timeout,
		})
		if err != nil {
			logger.Warn("category admin client unavailable", zap.Error(err))
		} else {
			attractionsProvider := grpcmarkadmin.NewAttractions(categoriesClient)
			attractionCases = &attractioncases.Application{
				List:   attractioncases.NewListHandler(attractionsProvider, logger),
				Get:    attractioncases.NewGetHandler(attractionsProvider, logger),
				Create: attractioncases.NewCreateHandler(attractionsProvider, logger),
				Update: attractioncases.NewUpdateHandler(attractionsProvider, logger),
				Delete: attractioncases.NewDeleteHandler(attractionsProvider, logger),
			}

			marksProvider := grpcmarkadmin.NewMarks(categoriesClient)
			markCases = &markcases.Application{
				List: markcases.NewListHandler(marksProvider, logger),
				Get:  markcases.NewGetHandler(marksProvider, logger),
				Edit: markcases.NewEditHandler(marksProvider),

				SetHidden: markcases.NewSetHiddenHandler(marksProvider, logger),
				Delete:    markcases.NewDeleteHandler(marksProvider, logger),
				Restore:   markcases.NewRestoreHandler(marksProvider, logger),
			}

			provider := grpcmarkadmin.NewCategories(categoriesClient)
			categoryCases = &categorycases.Application{
				List:   categorycases.NewListHandler(provider, logger),
				Get:    categorycases.NewGetHandler(provider, logger),
				Create: categorycases.NewCreateHandler(provider, logger),
				Update: categorycases.NewUpdateHandler(provider, logger),
				Delete: categorycases.NewDeleteHandler(provider, logger),
			}
		}
	}

	// Комментарии: отдельный сервис и отдельное соединение. Пустой адрес
	// выключает раздел — метка откроется без ленты, а не упадёт.
	var (
		commentsClient *pnlcommentadminclient.Client
		commentCases   *commentcases.Application
	)
	if addr := cfg.CommentAdmin.Address; addr != "" {
		commentsClient, err = pnlcommentadminclient.NewClient(pnlcommentadminclient.Config{
			Address: addr,
			Timeout: cfg.CommentAdmin.Timeout,
		})
		if err != nil {
			logger.Warn("comment admin client unavailable", zap.Error(err))
		} else {
			provider := grpccommentadmin.NewComments(commentsClient)
			commentCases = &commentcases.Application{
				List:    commentcases.NewListHandler(provider, logger),
				Remove:  commentcases.NewRemoveHandler(provider, logger),
				Restore: commentcases.NewRestoreHandler(provider, logger),
			}
		}
	} else {
		logger.Warn("comment admin address is empty, comments section disabled")
	}

	// Тикеты модерации: отдельный сервис. Пустой адрес выключает раздел.
	var (
		moderationClient *pnlmoderationadminclient.Client
		moderationCases  *moderationcases.Application
	)
	if addr := cfg.ModerationAdmin.Address; addr != "" {
		moderationClient, err = pnlmoderationadminclient.NewClient(pnlmoderationadminclient.Config{
			Address: addr,
			Timeout: cfg.ModerationAdmin.Timeout,
		})
		if err != nil {
			logger.Warn("moderation admin client unavailable", zap.Error(err))
		} else {
			provider := grpcmoderationadmin.NewCases(moderationClient)
			moderationCases = &moderationcases.Application{
				Queue:  moderationcases.NewQueueHandler(provider),
				List:   moderationcases.NewListHandler(provider, logger),
				Get:    moderationcases.NewGetHandler(provider, logger),
				Assign: moderationcases.NewAssignHandler(provider, logger),
				Review: moderationcases.NewReviewHandler(provider),
			}
		}
	} else {
		logger.Warn("moderation admin address is empty, moderation section disabled")
	}

	// Push: отдельный сервис. Пустой адрес выключает раздел, остальная
	// панель работает.
	var (
		pushesClient *pnlnotificationadminclient.Client
		pushCases    *pushcases.Application
	)
	if addr := cfg.NotificationAdmin.Address; addr != "" {
		pushesClient, err = pnlnotificationadminclient.NewClient(pnlnotificationadminclient.Config{
			Address: addr,
			Timeout: cfg.NotificationAdmin.Timeout,
		})
		if err != nil {
			logger.Warn("notification admin client unavailable", zap.Error(err))
		} else {
			provider := grpcnotificationadmin.NewPushes(pushesClient)
			pushCases = &pushcases.Application{
				SendToUser: pushcases.NewSendToUserHandler(provider, logger),
				Broadcast:  pushcases.NewBroadcastHandler(provider, logger),
			}
		}
	} else {
		logger.Warn("notification admin address is empty, push section disabled")
	}

	// Профиль для шапки: без social панель покажет имя из токена.
	var (
		profilesClient *pnlprofileclient.Client
		profilesPort   mecases.ProfileProvider
		profileEditor  usercases.ProfileEditor
	)
	if addr := cfg.Profile.Address; addr != "" {
		profilesClient, err = pnlprofileclient.NewClient(&pnlprofileclient.Config{
			Address: addr,
			Timeout: cfg.Profile.Timeout,
		})
		if err != nil {
			logger.Warn("profile client unavailable, header shows token name", zap.Error(err))
		} else {
			profilesPort = grpcprofile.NewProfiles(profilesClient)
			profileEditor = grpcprofile.NewEditor(profilesClient)
		}
		if moderationCases != nil {
			var candidateProfiles *pnlprofileclient.Client
			if profilesClient != nil {
				candidateProfiles = profilesClient
				moderationCases.Candidates = moderationcases.NewCandidatesHandler(authClient, users, candidateProfiles)
			} else {
				moderationCases.Candidates = moderationcases.NewCandidatesHandler(authClient, users, nil)
			}
		}
	}

	postCases, relay, db := newPosts(cfg, logger)
	var postScheduler *scheduler.Scheduler
	if postCases != nil {
		postScheduler = scheduler.New(postCases.PublishDue, postcases.DueBatch, logger)
	}
	integrationCases := newIntegrations(cfg, db, logger)

	return &Container{
		PostCases:        postCases,
		OutboxRelay:      relay,
		PostScheduler:    postScheduler,
		IntegrationCases: integrationCases,
		CategoryCases:    categoryCases,
		CommentCases:     commentCases,
		ModerationCases:  moderationCases,
		MarkCases:        markCases,
		AttractionCases:  attractionCases,
		PushCases:        pushCases,
		Me:               mecases.NewHandler(profilesPort, logger),
		UserCases: &usercases.Application{
			List:          usercases.NewListUsersHandler(authClient, authClient, logger),
			Get:           usercases.NewGetUserHandler(authClient, authClient, authClient, logger),
			UpdateProfile: usercases.NewUpdateProfileHandler(profileEditor),
			Card: usercases.NewGetCardHandler(
				authClient, authClient, authClient, marksPort, progressPort, logger,
			),
		},
		Logger:     logger,
		Monitoring: cfg.Monitoring,
		Auth:       authClient,
		users:      users,
		marks:      marksClient,
		progress:   progressClient,
		categories: categoriesClient,
		comments:   commentsClient,
		moderation: moderationClient,
		pushes:     pushesClient,
		profiles:   profilesClient,
		db:         db,
		cancel:     cancel,
	}, nil
}

// newPosts поднимает раздел постов: базу rtm_admin, S3 и outbox-релей.
//
// Как и прочие разделы, он не роняет панель: пустой pnldatabase.host или
// недоступная база выключают только посты. Выключенная Kafka не выключает
// ничего — события копятся в outbox и уйдут, когда шину включат.
func newPosts(cfg *config.Config, logger *zap.Logger) (*postcases.Application, *outbox.Relay, *gorm.DB) {
	if cfg.Database.Host == "" {
		logger.Warn("database host is empty, posts section disabled")
		return nil, nil, nil
	}

	db, err := pnldatabase.New(cfg.Database.Config(), logger)
	if err != nil {
		logger.Error("database unavailable, posts section disabled", zap.Error(err))
		return nil, nil, nil
	}
	if err := postgres.Migrate(db); err != nil {
		logger.Error("posts migration failed, posts section disabled", zap.Error(err))
		_ = pnldatabase.Close(db)
		return nil, nil, nil
	}

	// Без S3 раздел работает: посты, расписание и фото по ссылке хранилищу
	// не нужны. Отказывает только загрузка файлов — 503 на сам запрос.
	var files postcases.FileStorage
	if s3, err := pnlstorage.NewS3Storage(cfg.Storage, logger); err != nil {
		logger.Error("storage unavailable, post file uploads disabled", zap.Error(err))
		files = postcases.UnavailableStorage{Cause: err}
	} else {
		files = s3
	}

	repo := postgres.NewPosts(db)
	events := postgres.NewPostEvents(db, cfg.Kafka.Topic)
	tx := pnltxmanager.NewTxManager(db)
	cases := &postcases.Application{
		List:           postcases.NewListHandler(repo, logger),
		Get:            postcases.NewGetHandler(repo, logger),
		Create:         postcases.NewCreateHandler(repo, events, &tx, files, logger),
		Update:         postcases.NewUpdateHandler(repo, events, &tx, files, logger),
		Publish:        postcases.NewPublishHandler(repo, events, &tx, logger),
		Unschedule:     postcases.NewUnscheduleHandler(repo, events, &tx),
		Delete:         postcases.NewDeleteHandler(repo, events, &tx, logger),
		PublishDue:     postcases.NewPublishDueHandler(repo, events, &tx, logger),
		ReportDelivery: postcases.NewReportDeliveryHandler(repo, &tx, logger),
		RetryDelivery:  postcases.NewRetryDeliveryHandler(repo, events, &tx),
	}

	if !cfg.Kafka.Enabled || len(cfg.Kafka.Brokers) == 0 {
		logger.Warn("kafka disabled, post events stay in outbox until it is enabled")
		return cases, nil, db
	}
	p := pnlproducer.New(
		pnlproducer.DefaultConfig().
			WithBrokers(cfg.Kafka.Brokers...).
			WithTopic(cfg.Kafka.Topic),
		pnlproducer.WithLogger(logger),
	)
	return cases, outbox.NewRelay(postgres.NewOutboxStore(db), p, logger), db
}

// newIntegrations живёт в той же базе rtm_admin, что и посты. Без ключа
// шифрования раздел выключается целиком: сохранить токен открытым
// текстом хуже, чем не дать его сохранить.
func newIntegrations(cfg *config.Config, db *gorm.DB, logger *zap.Logger) *integrationcases.Application {
	if db == nil {
		return nil
	}
	secrets, err := crypto.New(cfg.Integrations.SecretKey)
	if err != nil {
		logger.Warn("integrations section disabled", zap.Error(err))
		return nil
	}
	tx := pnltxmanager.NewTxManager(db)
	return integrationcases.New(
		postgres.NewIntegrations(db, secrets),
		postgres.NewIntegrationEvents(db, cfg.Kafka.Topic),
		&tx,
	)
}

func (c *Container) Close() error {
	c.cancel()
	_ = c.users.Close()
	if c.marks != nil {
		_ = c.marks.Close()
	}
	if c.progress != nil {
		_ = c.progress.Close()
	}
	if c.categories != nil {
		_ = c.categories.Close()
	}
	if c.moderation != nil {
		_ = c.moderation.Close()
	}
	if c.comments != nil {
		_ = c.comments.Close()
	}
	if c.pushes != nil {
		_ = c.pushes.Close()
	}
	if c.profiles != nil {
		_ = c.profiles.Close()
	}
	if c.db != nil {
		_ = pnldatabase.Close(c.db)
	}
	return c.Auth.Close()
}
