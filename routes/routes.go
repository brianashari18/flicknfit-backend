package routes

import (
	"flicknfit_backend/container"
	"flicknfit_backend/middlewares"
	"log"

	"github.com/gofiber/fiber/v2"
	fiberSwagger "github.com/swaggo/fiber-swagger"
	"gorm.io/gorm"
)

// SetupRoutes sets up all API routes for the application with clean structure.
func SetupRoutes(app *fiber.App, db *gorm.DB, container *container.Container) {
	// Setup common security and performance middlewares
	middlewares.SetupCommonMiddlewares(app)

	// Add global error handling middlewares
	app.Use(middlewares.ErrorHandler())
	app.Use(middlewares.RecoverHandler())

	// Setup Swagger documentation
	app.Get("/swagger/*", fiberSwagger.WrapHandler)

	// Direct route registration for debugging
	app.Post("/api/v1/debug/upload", container.Controllers.Upload.UploadImage)
	
	// Debug route to list buckets
	app.Get("/api/v1/debug/buckets", func(c *fiber.Ctx) error {
		buckets, err := container.Services.SupabaseStorage.ListBuckets()
		if err != nil {
			return c.Status(500).SendString(err.Error())
		}
		return c.JSON(buckets)
	})

	// Setup API routes
	setupAPIRoutes(app, container)
}

// setupAPIRoutes configures all API routes
func setupAPIRoutes(app *fiber.App, container *container.Container) {
	api := app.Group("/api/v1")

	// Setup API-specific middlewares
	middlewares.SetupAPIMiddlewares(api)

	// Test route
	api.Get("/ping", func(c *fiber.Ctx) error {
		return c.Status(200).JSON(fiber.Map{"message": "pong"})
	})

	// Setup upload routes - Move to top for priority
	setupUploadRoutes(api, container)

	// Setup user routes
	setupUserRoutes(api, container)

	// Setup product routes
	setupProductRoutes(api, container)

	// Setup brand routes
	setupBrandRoutes(api, container)

	// Setup saved items routes
	setupsavedItemsRoutes(api, container)
	// Setup new feature routes
	setupFavoriteRoutes(api, container)
	setupReviewRoutes(api, container)
	setupWardrobeRoutes(api, container)
	// Setup content routes
	setupContentRoutes(api, container)
	// Setup AI prediction routes
	setupAIRoutes(api, container)

	// Setup scan history routes
	setupScanHistoryRoutes(api, container)

	// Setup tracking routes
	setupTrackingRoutes(api, container)

	// Setup OAuth routes
	setupOAuthRoutes(api, container)

	// Setup dashboard routes
	setupDashboardRoutes(api, container)
}

// setupUserRoutes configures all user-related routes
func setupUserRoutes(api fiber.Router, c *container.Container) {
	// Authentication routes (public with rate limiting)
	authRoutes := api.Group("/auth")
	middlewares.SetupAuthMiddlewares(authRoutes)

	authRoutes.Post("/register", c.Controllers.User.RegisterUser)
	authRoutes.Post("/login", c.Controllers.User.LoginUser)
	authRoutes.Post("/forgot-password", c.Controllers.User.ForgotPassword)
	authRoutes.Post("/verify-otp", c.Controllers.User.VerifyOTP)
	authRoutes.Post("/reset-password", c.Controllers.User.ResetPassword)
	authRoutes.Post("/refresh-token", c.Controllers.User.RefreshToken)

	// User management routes (requires authentication)
	userRoutes := api.Group("/users")
	userRoutes.Use(middlewares.AuthMiddleware())
	userRoutes.Post("/logout", c.Controllers.User.LogoutUser)
	userRoutes.Get("/me", c.Controllers.User.GetUserByAccessToken)
	userRoutes.Patch("/edit-profile", c.Controllers.User.EditProfile)

	// Admin user routes (requires authentication + admin role)
	userAdminRoutes := api.Group("/admin/users")
	userAdminRoutes.Use(middlewares.AuthMiddleware(), middlewares.AdminMiddleware())
	userAdminRoutes.Post("/", c.Controllers.User.AdminCreateUser)
	userAdminRoutes.Get("/", c.Controllers.User.AdminGetAllUsers)
	userAdminRoutes.Get("/:id", c.Controllers.User.AdminGetUserByID)
	userAdminRoutes.Put("/:id", c.Controllers.User.AdminUpdateUser)
	userAdminRoutes.Delete("/:id", c.Controllers.User.AdminDeleteUser)
}

// setupProductRoutes configures all product-related routes
func setupProductRoutes(api fiber.Router, c *container.Container) {
	// Public product routes
	productRoutes := api.Group("/products")
	productRoutes.Get("/", c.Controllers.Product.GetAllProductsPublic)
	productRoutes.Get("/:id", c.Controllers.Product.GetProductPublicByID)
	productRoutes.Get("/search", c.Controllers.Product.SearchProductsPublic)
	productRoutes.Get("/filter", c.Controllers.Product.GetAllProductsPublicWithFilter)

	// Admin product routes
	productAdminRoutes := api.Group("/admin/products")
	productAdminRoutes.Use(middlewares.AuthMiddleware(), middlewares.AdminMiddleware())
	productAdminRoutes.Post("/", c.Controllers.Product.AdminCreateProduct)
	productAdminRoutes.Get("/", c.Controllers.Product.AdminGetAllProducts)
	productAdminRoutes.Get("/:id", c.Controllers.Product.AdminGetProductByID)
	productAdminRoutes.Put("/:id", c.Controllers.Product.AdminUpdateProduct)
	productAdminRoutes.Delete("/:id", c.Controllers.Product.AdminDeleteProduct)
}

// setupBrandRoutes configures all brand-related routes
func setupBrandRoutes(api fiber.Router, c *container.Container) {
	// Public brand routes
	brandRoutes := api.Group("/brands")
	brandRoutes.Get("/", c.Controllers.Brand.GetAllBrands)
	brandRoutes.Get("/:id", c.Controllers.Brand.GetBrandByID)

	// Admin brand routes
	brandAdminRoutes := api.Group("/admin/brands")
	brandAdminRoutes.Use(middlewares.AuthMiddleware(), middlewares.AdminMiddleware())
	brandAdminRoutes.Post("/", c.Controllers.Brand.AdminCreateBrand)
	brandAdminRoutes.Put("/:id", c.Controllers.Brand.AdminUpdateBrand)
	brandAdminRoutes.Delete("/:id", c.Controllers.Brand.AdminDeleteBrand)
}

// setupsavedItemsRoutes configures all saved items routes
func setupsavedItemsRoutes(api fiber.Router, c *container.Container) {
	// All saved-items routes require authentication
	savedItemsRoutes := api.Group("/savedItems")
	savedItemsRoutes.Use(middlewares.AuthMiddleware())
	savedItemsRoutes.Get("/", c.Controllers.SavedItems.GetUserSavedItems)
	savedItemsRoutes.Post("/", c.Controllers.SavedItems.AddProductItemToSavedItems)
	savedItemsRoutes.Put("/:itemId", c.Controllers.SavedItems.UpdateProductItemInSavedItems)
	savedItemsRoutes.Delete("/:itemId", c.Controllers.SavedItems.RemoveProductItemFromSavedItems)
}

// setupFavoriteRoutes configures all favorite-related routes
func setupFavoriteRoutes(api fiber.Router, c *container.Container) {
	// All favorite routes require authentication
	favoriteRoutes := api.Group("/favorites")
	favoriteRoutes.Use(middlewares.AuthMiddleware())
	favoriteRoutes.Get("/", c.Controllers.Favorite.GetUserFavorites)
	favoriteRoutes.Post("/:productId", c.Controllers.Favorite.ToggleFavorite)
	favoriteRoutes.Delete("/:productId", c.Controllers.Favorite.RemoveFavorite)
}

// setupReviewRoutes configures all review-related routes
func setupReviewRoutes(api fiber.Router, c *container.Container) {
	// Public review routes
	reviewRoutes := api.Group("/reviews")
	reviewRoutes.Get("/product/:productId", c.Controllers.Review.GetProductReviews)
	reviewRoutes.Get("/product/:productId/stats", c.Controllers.Review.GetProductReviewStats)

	// Authenticated review routes
	authReviewRoutes := api.Group("/reviews")
	authReviewRoutes.Use(middlewares.AuthMiddleware())
	authReviewRoutes.Post("/", c.Controllers.Review.CreateReview)
	authReviewRoutes.Put("/:reviewId", c.Controllers.Review.UpdateReview)
	authReviewRoutes.Delete("/:reviewId", c.Controllers.Review.DeleteReview)
	authReviewRoutes.Get("/user", c.Controllers.Review.GetUserReviews)
}

// setupWardrobeRoutes configures all wardrobe-related routes
func setupWardrobeRoutes(api fiber.Router, c *container.Container) {
	// All wardrobe routes require authentication
	wardrobeRoutes := api.Group("/wardrobe")
	wardrobeRoutes.Use(middlewares.AuthMiddleware())
	wardrobeRoutes.Get("/", c.Controllers.Wardrobe.GetUserWardrobe)
	wardrobeRoutes.Post("/", c.Controllers.Wardrobe.CreateWardrobeItem)
	wardrobeRoutes.Put("/:itemId", c.Controllers.Wardrobe.UpdateWardrobeItem)
	wardrobeRoutes.Delete("/:itemId", c.Controllers.Wardrobe.DeleteWardrobeItem)
	wardrobeRoutes.Get("/categories", c.Controllers.Wardrobe.GetWardrobeCategories)
}

// setupAIRoutes configures all AI prediction-related routes
func setupAIRoutes(api fiber.Router, c *container.Container) {
	// All AI prediction routes require authentication
	aiRoutes := api.Group("/ai")
	aiRoutes.Use(middlewares.AuthMiddleware())

	// AI prediction endpoints
	predictionRoutes := aiRoutes.Group("/predict")
	predictionRoutes.Post("/skin-color-tone", c.Controllers.AI.PredictSkinColorTone)
	predictionRoutes.Post("/woman-body-scan", c.Controllers.AI.PredictWomanBodyScan)
	predictionRoutes.Post("/men-body-scan", c.Controllers.AI.PredictMenBodyScan)
}

// setupScanHistoryRoutes configures all scan history-related routes
func setupScanHistoryRoutes(api fiber.Router, c *container.Container) {
	// All scan history routes require authentication
	historyRoutes := api.Group("/history")
	historyRoutes.Use(middlewares.AuthMiddleware())

	// Face scan history
	historyRoutes.Get("/face", c.Controllers.ScanHistory.GetFaceScanHistories)
	historyRoutes.Delete("/face/:id", c.Controllers.ScanHistory.DeleteFaceScanHistory)

	// Body scan history
	historyRoutes.Get("/body", c.Controllers.ScanHistory.GetBodyScanHistories)
	historyRoutes.Delete("/body/:id", c.Controllers.ScanHistory.DeleteBodyScanHistory)

	// Decrypt and serve scan image
	historyRoutes.Get("/image", c.Controllers.ScanHistory.GetScanImage)
}

// setupTrackingRoutes configures product click tracking routes
func setupTrackingRoutes(api fiber.Router, c *container.Container) {
	// Tracking routes - public (no auth required for click tracking)
	// This allows anonymous users to click and be tracked
	trackingRoutes := api.Group("/track")

	// Click tracking with redirect
	trackingRoutes.Get("/click/product/:id", c.Controllers.Tracking.TrackProductClick)
}

// setupOAuthRoutes sets up OAuth authentication routes
func setupOAuthRoutes(app fiber.Router, c *container.Container) {
	// OAuth routes (public - no auth required)
	oauthRoutes := app.Group("/auth")

	// Google OAuth login
	oauthRoutes.Post("/google", c.Controllers.OAuth.GoogleLogin)

	// Facebook OAuth login
	oauthRoutes.Post("/facebook", c.Controllers.OAuth.FacebookLogin)
}

// setupDashboardRoutes sets up admin dashboard routes
func setupDashboardRoutes(app fiber.Router, c *container.Container) {
	// Admin dashboard API routes (public for demo purposes)
	dashboardRoutes := app.Group("/admin/dashboard")
	// dashboardRoutes.Use(middlewares.AuthMiddleware()) // Commented out for demo - enable for production

	dashboardRoutes.Get("/stats", c.Controllers.Dashboard.GetDashboardStats)
	dashboardRoutes.Get("/user-analytics", c.Controllers.Dashboard.GetUserAnalytics)
	dashboardRoutes.Get("/product-analytics", c.Controllers.Dashboard.GetProductAnalytics)
	dashboardRoutes.Get("/revenue-analytics", c.Controllers.Dashboard.GetRevenueAnalytics)
}

// setupUploadRoutes configures all upload-related routes
func setupUploadRoutes(api fiber.Router, c *container.Container) {
	log.Println("Registering upload routes...")
	
	// Explicitly check if controller is nil
	if c.Controllers.Upload == nil {
		log.Fatal("Upload controller is nil!")
	}

	uploadRoutes := api.Group("/upload")
	uploadRoutes.Use(middlewares.AuthMiddleware())
	
	// Add a debug route without auth to verify group works
	uploadRoutes.Get("/ping", func(ctx *fiber.Ctx) error {
		return ctx.SendString("Upload route ping")
	})

	uploadRoutes.Post("/image", func(ctx *fiber.Ctx) error {
		log.Println("Upload image handler hit!")
		return c.Controllers.Upload.UploadImage(ctx)
	})

	// Debug route to generate signed URL
	uploadRoutes.Get("/sign", func(ctx *fiber.Ctx) error {
		path := ctx.Query("path")
		if path == "" {
			return ctx.Status(400).SendString("path is required")
		}
		signedURL, err := c.Services.SupabaseStorage.GetSignedURL(path, 3600)
		if err != nil {
			return ctx.Status(500).SendString(err.Error())
		}
		return ctx.SendString(signedURL)
	})
}

// setupContentRoutes configures all content-related routes
func setupContentRoutes(api fiber.Router, c *container.Container) {
	// Public content routes (no authentication required)
	contentRoutes := api.Group("/content")
	contentRoutes.Get("/faqs", c.Controllers.Content.GetFAQs)
	contentRoutes.Get("/support-topics", c.Controllers.Content.GetSupportTopics)
	contentRoutes.Get("/privacy-sections", c.Controllers.Content.GetPrivacySections)
}
