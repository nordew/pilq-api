package server

import (
	"crypto/subtle"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/limiter"

	"pilq/docs"
	"pilq/internal/config"
	"pilq/internal/handler"
	"pilq/internal/handler/middleware"
	waitlisthandler "pilq/internal/handler/waitlist"
	"pilq/pkg/apperr"
)

type Handlers struct {
	Waitlist *waitlisthandler.Handler
}

func New(cfg config.Config, h Handlers) *fiber.App {
	fiberCfg := fiber.Config{
		ErrorHandler: middleware.ErrorHandler,
		BodyLimit:    cfg.HTTP.BodyLimit,
	}

	if proxies := cfg.HTTP.Proxies(); len(proxies) > 0 {
		fiberCfg.TrustProxy = true
		fiberCfg.TrustProxyConfig = fiber.TrustProxyConfig{
			Proxies: proxies,
		}
	}

	app := fiber.New(fiberCfg)

	app.Get("/health", handler.Health)
	app.Get("/metrics", metricsGuard(cfg.HTTP.MetricsToken), handler.Metrics())

	app.Use(middleware.RayID())
	app.Use(middleware.Metrics())

	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORS.Origins(),
		AllowMethods: cfg.CORS.Methods(),
		AllowHeaders: cfg.CORS.Headers(),
		MaxAge:       cfg.CORS.MaxAge,
	}))

	app.Get("/", handler.Root)

	if cfg.IsDev() {
		docs.Register(app)
	}

	api := app.Group("/api/v1",
		limiter.New(limiter.Config{
			Max:               cfg.RateLimit.Max,
			Expiration:        cfg.RateLimit.Expiration,
			LimiterMiddleware: limiter.SlidingWindow{},
			KeyGenerator: func(c fiber.Ctx) string {
				return c.IP()
			},
			LimitReached: func(c fiber.Ctx) error {
				return apperr.New(apperr.KindTooManyRequests, "rate limit exceeded")
			},
		}),
	)
	h.Waitlist.Register(api)

	return app
}

func metricsGuard(token string) fiber.Handler {
	return func(c fiber.Ctx) error {
		if token == "" {
			return c.Next()
		}

		if subtle.ConstantTimeCompare([]byte(c.Get("Authorization")), []byte("Bearer "+token)) != 1 {
			return apperr.Unauthorized("unauthorized")
		}

		return c.Next()
	}
}
