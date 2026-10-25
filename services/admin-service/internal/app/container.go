package app

import (
	"context"

	commentadminclient "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/commentadmin"
	markadminclient "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/markadmin"
	notificationadminclient "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/notificationadmin"
	profileclient "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/profile"
	progressclient "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/progress"
	markclient "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/stats/mark"
	userclient "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/user"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/rbac"
	attractioncases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/attraction"
	categorycases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/category"
	commentcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/comment"
	markcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/mark"
	mecases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/me"
	pushcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/push"
	usercases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/user"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/config"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/grpc/auth"
	grpccommentadmin "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/grpc/commentadmin"
	grpcmarkadmin "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/grpc/markadmin"
	grpcnotificationadmin "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/grpc/notificationadmin"
	grpcprofile "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/grpc/profile"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/grpc/stats"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/permission"
	"go.uber.org/zap"
)

type Container struct {
	UserCases       *usercases.Application
	CategoryCases   *categorycases.Application
	MarkCases       *markcases.Application
	CommentCases    *commentcases.Application
	AttractionCases *attractioncases.Application
	PushCases       *pushcases.Application
	Me              *mecases.Handler
	Logger          *zap.Logger
	// Monitoring — адреса Prometheus и Loki: прокси без своей логики,
	// поэтому в контейнер попадает конфиг, а не use case.
	Monitoring config.Monitoring

	Auth *auth.Client

	users      *userclient.Client
	marks      *markclient.Client
	progress   *progressclient.Client
	categories *markadminclient.Client
	comments   *commentadminclient.Client
	pushes     *notificationadminclient.Client
	profiles   *profileclient.Client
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
	users, err := userclient.NewClient(&userclient.Config{
		Address: cfg.Auth.Address,
		Timeout: cfg.Auth.Timeout,
	})
	if err != nil {
		_ = authClient.Close()
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	rbac.RegisterInBackground(ctx, users, permission.Service, permission.All, logger)

	// Источники статистики необязательные: пустой адрес или недоступный
	// сервис гасят блок цифр, но карточка и модерация продолжают работать.
	var (
		marksClient    *markclient.Client
		progressClient *progressclient.Client
		marksPort      usercases.MarkStatsProvider
		progressPort   usercases.ProgressProvider
	)

	if addr := cfg.MarkStats.Address; addr != "" {
		marksClient, err = markclient.NewClient(markclient.Config{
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
		progressClient, err = progressclient.NewClient(&progressclient.Config{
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
		categoriesClient *markadminclient.Client
		categoryCases    *categorycases.Application
		markCases        *markcases.Application
		attractionCases  *attractioncases.Application
	)
	if addr := cfg.MarkAdmin.Address; addr != "" {
		categoriesClient, err = markadminclient.NewClient(markadminclient.Config{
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
		commentsClient *commentadminclient.Client
		commentCases   *commentcases.Application
	)
	if addr := cfg.CommentAdmin.Address; addr != "" {
		commentsClient, err = commentadminclient.NewClient(commentadminclient.Config{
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

	// Push: отдельный сервис. Пустой адрес выключает раздел, остальная
	// панель работает.
	var (
		pushesClient *notificationadminclient.Client
		pushCases    *pushcases.Application
	)
	if addr := cfg.NotificationAdmin.Address; addr != "" {
		pushesClient, err = notificationadminclient.NewClient(notificationadminclient.Config{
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
		profilesClient *profileclient.Client
		profilesPort   mecases.ProfileProvider
	)
	if addr := cfg.Profile.Address; addr != "" {
		profilesClient, err = profileclient.NewClient(&profileclient.Config{
			Address: addr,
			Timeout: cfg.Profile.Timeout,
		})
		if err != nil {
			logger.Warn("profile client unavailable, header shows token name", zap.Error(err))
		} else {
			profilesPort = grpcprofile.NewProfiles(profilesClient)
		}
	}

	return &Container{
		CategoryCases:   categoryCases,
		CommentCases:    commentCases,
		MarkCases:       markCases,
		AttractionCases: attractionCases,
		PushCases:       pushCases,
		Me:              mecases.NewHandler(profilesPort, logger),
		UserCases: &usercases.Application{
			List: usercases.NewListUsersHandler(authClient, authClient, logger),
			Get:  usercases.NewGetUserHandler(authClient, authClient, authClient, logger),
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
		pushes:     pushesClient,
		profiles:   profilesClient,
		cancel:     cancel,
	}, nil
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
	if c.comments != nil {
		_ = c.comments.Close()
	}
	if c.pushes != nil {
		_ = c.pushes.Close()
	}
	if c.profiles != nil {
		_ = c.profiles.Close()
	}
	return c.Auth.Close()
}
