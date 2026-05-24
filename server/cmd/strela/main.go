package main

import (
	"database/sql"
	"net/http"
	"os"

	"github.com/StrelaDevelop/Backend/docs"
	"github.com/StrelaDevelop/Backend/internal/handler"
	"github.com/StrelaDevelop/Backend/internal/repository"
	"github.com/StrelaDevelop/Backend/internal/service"
	"github.com/StrelaDevelop/Backend/migrations"
	"github.com/go-chi/chi/v5"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	envDatabase := os.Getenv("DATABASE")
	if envDatabase == "" {
		panic("DATABASE is not set")
	}

	envSecret := os.Getenv("JWT_SECRET")
	if envSecret == "" {
		panic("JWT_SECRET is not set")
	}

	envFaceServiceURL := os.Getenv("FACE_SERVICE_URL")
	if envFaceServiceURL == "" {
		panic("FACE_SERVICE_URL is not set")
	}

	envPassportEncryptionKey := os.Getenv("PASSPORT_ENCRYPTION_KEY")
	if envPassportEncryptionKey == "" {
		panic("PASSPORT_ENCRYPTION_KEY is not set")
	}

	db, err := sql.Open("pgx", envDatabase)
	if err != nil {
		panic(err)
	}

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		panic(err)
	}
	fs, err := iofs.New(migrations.FS, ".")
	if err != nil {
		panic(err)
	}
	migrator, err := migrate.NewWithInstance("iofs", fs, "postgres", driver)
	if err != nil {
		panic(err)
	}
	err = migrator.Up()
	if err != nil && err != migrate.ErrNoChange {
		panic(err)
	}

	usersRepository := repository.NewUsersRepository(db)
	productsRepository := repository.NewProductsRepository(db)
	pharmaciesRepository := repository.NewPharmaciesRepository(db)
	listsRepository := repository.NewListsRepository(db)
	productXrefsRepository := repository.NewProductXrefsRepository(db)
	ordersRepository := repository.NewOrdersRepository(db)

	jwtService := service.NewJwtService(envSecret)
	faceAuthService := service.NewFaceAuthService(envFaceServiceURL)
	ePrescriptionRegistryService := service.NewMockEPrescriptionRegistryService()

	handlerUsers := handler.NewUsersHandler(usersRepository, jwtService, faceAuthService, envPassportEncryptionKey)
	handlerLists := handler.NewListsHandler(listsRepository, jwtService)
	handlerProducts := handler.NewProductsHandler(productsRepository, productXrefsRepository, jwtService)
	handlerPharmacies := handler.NewPharmaciesHandler(pharmaciesRepository, jwtService)
	handlerOrders := handler.NewOrdersHandler(ordersRepository, usersRepository, productsRepository, jwtService)
	handlerPharmacyWorkflow := handler.NewPharmacyWorkflowHandler(usersRepository, ordersRepository, faceAuthService, ePrescriptionRegistryService, envPassportEncryptionKey)

	v1 := chi.NewRouter()
	v1.Mount("/users", handlerUsers.Routes())
	v1.Mount("/lists", handlerLists.Routes())
	v1.Mount("/products", handlerProducts.Routes())
	v1.Mount("/pharmacies", handlerPharmacies.Routes())
	v1.Mount("/orders", handlerOrders.Routes())
	v1.Mount("/pharmacy", handlerPharmacyWorkflow.Routes())

	api := chi.NewRouter()
	api.Mount("/v1", v1)

	router := chi.NewRouter()
	router.Use(corsMiddleware)
	router.Mount("/api", api)

	router.Get("/swagger", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/", http.StatusMovedPermanently)
	})
	router.Handle("/swagger/*", http.StripPrefix("/swagger", docs.Handler()))

	server := http.Server{Addr: ":8080", Handler: router}
	err = server.ListenAndServe()
	if err != http.ErrServerClosed {
		panic(err)
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
