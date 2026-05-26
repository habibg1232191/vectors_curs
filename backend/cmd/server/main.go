package main

import (
	"database/sql"
	"log/slog"
	"net/http"
	"vectors_curs/internal/config"
	handler "vectors_curs/internal/handler/http"
	"vectors_curs/internal/repo/postgres"
	"vectors_curs/internal/usecase"
	"vectors_curs/pkg/jwt"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	cfg := config.MustLoad()
	slog.Info("starting server", "addr", cfg.HTTPServer.Address)

	db, err := sql.Open("postgres", cfg.Postgres.DSN())
	if err != nil {
		panic(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		panic(err)
	}

	jwtManager := jwt.NewManager(cfg.JWT.Secret, cfg.JWT.TTL)

	userRepo := postgres.NewUserPostgresRepo(db)
	roleRepo := postgres.NewRolePostgresRepo(db)
	groupRepo := postgres.NewGroupPostgresRepo(db)
	disciplineRepo := postgres.NewDisciplinePostgresRepo(db)
	exerciseRepo := postgres.NewExercisePostgresRepo(db)
	testRepo := postgres.NewTestPostgresRepo(db)
	attemptRepo := postgres.NewAttemptPostgresRepo(db)
	theoryRepo := postgres.NewTheoryPostgresRepo(db)
	logRepo := postgres.NewLogPostgresRepo(db)

	authService := usecase.NewAuthService(userRepo, roleRepo, logRepo, jwtManager)
	profileService := usecase.NewProfileService(userRepo)
	adminService := usecase.NewAdminService(userRepo, roleRepo, groupRepo, disciplineRepo, attemptRepo, logRepo)
	teacherService := usecase.NewTeacherService(exerciseRepo, testRepo, theoryRepo, attemptRepo, roleRepo, logRepo, groupRepo, disciplineRepo, userRepo)
	studentService := usecase.NewStudentService(userRepo, testRepo, exerciseRepo, attemptRepo, theoryRepo, roleRepo, logRepo)

	authHandler := handler.NewAuthHandler(authService)
	profileHandler := handler.NewProfileHandler(profileService)
	adminHandler := handler.NewAdminHandler(adminService)
	teacherHandler := handler.NewTeacherHandler(teacherService)
	studentHandler := handler.NewStudentHandler(studentService)

	r := gin.Default()
	r.Use(handler.CORSMiddleware())
	r.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	api := r.Group("/api")
	authHandler.RegisterRoutes(api.Group("/auth"))

	protected := api.Group("")
	protected.Use(handler.AuthMiddleware(jwtManager))
	profileHandler.RegisterRoutes(protected)

	admin := protected.Group("/admin")
	admin.Use(handler.RequireRoles("admin"))
	adminHandler.RegisterRoutes(admin)

	teacher := protected.Group("/teacher")
	teacher.Use(handler.RequireRoles("teacher", "admin"))
	teacherHandler.RegisterRoutes(teacher)

	student := protected.Group("/student")
	student.Use(handler.RequireRoles("student"))
	studentHandler.RegisterRoutes(student)

	if err := r.Run(cfg.HTTPServer.Address); err != nil {
		slog.Error("server stopped", "error", err)
	}
}
