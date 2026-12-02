package handler

import (
	"net/http"
	"sync"
	"wakaf/config"
	"wakaf/factory"
	"wakaf/pkg/helper"
	"wakaf/utils/database/postgres"
	"wakaf/utils/database/redis"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// Vercel's Go runtime loads this package once per warm container and
// reuses it across invocations, so the Echo app and its DB/Redis
// connections are built lazily on first request and kept alive for
// subsequent ones (similar to a long-lived process, just cold-started
// on demand instead of always-on).
var (
	echoApp *echo.Echo
	once    sync.Once
)

func buildApp() *echo.Echo {
	cfg := config.Getconfig()
	db := postgres.InitDBPostgres(cfg)
	redisClient := redis.InitRedis(cfg)

	log := helper.Logger()
	log.Info("Connecting Postgres (serverless cold start)")

	helper.InitMigrate(db)

	e := echo.New()
	e.Pre(middleware.RemoveTrailingSlash())
	e.Use(middleware.Logger())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
		AllowMethods: []string{echo.GET, echo.POST, echo.PUT, echo.DELETE},
	}))

	factory.InitFactory(e, db, &redisClient, &log)

	// Health/keep-alive endpoint. Supabase pauses a free-tier project after
	// 7 days with no database activity, so a periodic hit here (see the
	// "crons" entry in vercel.json) runs a trivial query to keep the
	// project counted as active, well within that window.
	e.GET("/health", func(c echo.Context) error {
		sqlDB, err := db.DB()
		if err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{
				"status": "error",
				"error":  err.Error(),
			})
		}

		if err := sqlDB.Ping(); err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{
				"status": "error",
				"error":  err.Error(),
			})
		}

		var result int
		if err := db.Raw("SELECT 1").Scan(&result).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{
				"status": "error",
				"error":  err.Error(),
			})
		}

		return c.JSON(http.StatusOK, echo.Map{
			"status": "ok",
		})
	})

	return e
}

// Handler is the Vercel Go serverless entrypoint. vercel.json routes every
// request here; Echo's own router then dispatches by path internally.
func Handler(w http.ResponseWriter, r *http.Request) {
	once.Do(func() {
		echoApp = buildApp()
	})
	echoApp.ServeHTTP(w, r)
}
