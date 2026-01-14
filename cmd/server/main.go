package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/azharfirdaus/blog-platform/cmd/config"
	"github.com/azharfirdaus/blog-platform/dao"
	"github.com/azharfirdaus/blog-platform/db"
	"github.com/azharfirdaus/blog-platform/handler"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	mysqlCfg, err := config.LoadMySQLConfig()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	sqlxDB := db.NewMySQL(mysqlCfg.DSN())
	userRepo := dao.NewUserMySQL(sqlxDB)
	postRepo := dao.NewPostMySQL(sqlxDB)
	commentRepo := dao.NewCommentMySQL(sqlxDB)

	jwtSecret := os.Getenv("JWT_SECRET")

	userHandler := handler.NewUserHandler(jwtSecret, userRepo, postRepo, commentRepo)
	postHandler := handler.NewPostHandler(userRepo, postRepo, commentRepo)
	commentHandler := handler.NewCommentHandler(userRepo, postRepo, commentRepo)
	jwtHandler := handler.NewJWTHandler(jwtSecret)
	postValidationHandler := handler.NewPostValidationHandler()
	getValidationHandler := handler.NewGetValidationHandler()
	putValidationHandler := handler.NewPutValidationHandler()
	deleteValidationHandler := handler.NewDeleteValidationHandler()

	mux := http.NewServeMux()

	mux.Handle(
		"/register",
		postValidationHandler.Validate(http.HandlerFunc(userHandler.Register)),
	)
	mux.Handle(
		"/login",
		postValidationHandler.Validate(http.HandlerFunc(userHandler.Login)),
	)
	mux.Handle(
		"/posts/create",
		postValidationHandler.Validate(jwtHandler.Protect(http.HandlerFunc(postHandler.CreatePost))),
	)
	mux.Handle(
		"/posts",
		getValidationHandler.Validate(jwtHandler.Protect(http.HandlerFunc(postHandler.GetPostsByAuthorID))),
	)
	mux.Handle(
		"/posts/",
		getValidationHandler.Validate(jwtHandler.Protect(http.HandlerFunc(postHandler.GetPostByID))),
	)
	mux.Handle(
		"/posts/update",
		putValidationHandler.Validate(jwtHandler.Protect(http.HandlerFunc(postHandler.UpdatePost))),
	)
	mux.Handle(
		"/posts/delete",
		deleteValidationHandler.Validate(jwtHandler.Protect(http.HandlerFunc(postHandler.DeletePost))),
	)
	mux.Handle(
		"/posts/:id/comments",
		postValidationHandler.Validate(jwtHandler.Protect(http.HandlerFunc(commentHandler.CreateComment))),
	)
	mux.Handle(
		"/posts/:id/comments",
		getValidationHandler.Validate(jwtHandler.Protect(http.HandlerFunc(commentHandler.GetCommentsByPostID))),
	)

	fmt.Print("Server is running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
