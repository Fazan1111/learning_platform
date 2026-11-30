package routers

import (
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"aipath/backend/config"
	authFirebase "aipath/backend/internal/auth/firebase"
	authHandler "aipath/backend/internal/auth/handler"
	authMail "aipath/backend/internal/auth/mail"
	authService "aipath/backend/internal/auth/service"
	catalogHandler "aipath/backend/internal/catalog/handler"
	catalogRepo "aipath/backend/internal/catalog/repo"
	catalogService "aipath/backend/internal/catalog/service"
	learningHandler "aipath/backend/internal/learning/handler"
	learningRepo "aipath/backend/internal/learning/repo"
	learningService "aipath/backend/internal/learning/service"
)

// ModuleDependencies contains infrastructure and configuration shared by module constructors.
type ModuleDependencies struct {
	Database *gorm.DB
	Cache    *redis.Client
	Auth     config.Auth
}

// moduleHandlers contains the optional feature modules exposed by the API.
type moduleHandlers struct {
	Catalog  *catalogHandler.PublicCatalogHandler
	Auth     *authHandler.AuthHandler
	Learning *learningHandler.LearningStateHandler
}

// newModuleHandlers constructs repositories, services, and HTTP handlers for every enabled module.
func newModuleHandlers(dependencies ModuleDependencies) (moduleHandlers, error) {
	moduleHandlerSet := moduleHandlers{
		Catalog: catalogHandler.NewPublicCatalogHandler(
			catalogService.NewPublicCatalogService(
				catalogRepo.NewPublicCatalogRepository(dependencies.Database),
			),
		),
	}
	if !dependencies.Auth.Enabled {
		return moduleHandlerSet, nil
	}

	authMailer, err := authMail.FromEnvironment(dependencies.Auth.Origin, dependencies.Auth.SecureCookies)
	if err != nil {
		return moduleHandlers{}, err
	}
	firebaseProvider, err := authFirebase.NewProvider(dependencies.Auth.FirebaseProjectID)
	if err != nil {
		return moduleHandlers{}, err
	}
	authenticationService := authService.NewAuthService(
		dependencies.Database, dependencies.Auth.SigningKey, dependencies.Auth.Origin, authMailer,
	)
	moduleHandlerSet.Auth = authHandler.NewAuthHandler(
		authenticationService, dependencies.Cache, dependencies.Auth.Origin,
		dependencies.Auth.SecureCookies, firebaseProvider,
	)

	learningRepository := learningRepo.NewLearningStateRepository(dependencies.Database)
	learningStateService := learningService.NewLearningStateService(learningRepository)
	moduleHandlerSet.Learning = learningHandler.NewLearningStateHandler(learningStateService)
	return moduleHandlerSet, nil
}
