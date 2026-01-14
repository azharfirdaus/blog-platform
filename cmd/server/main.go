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

	mux := http.NewServeMux()
	mux.HandleFunc("/register", userHandler.Register)
	mux.HandleFunc("/login", userHandler.Login)
	mux.HandleFunc("/logout", userHandler.Logout)

	mux.Handle(
		"/posts/create",
		jwtHandler.Protect(http.HandlerFunc(postHandler.CreatePost)),
	)
	mux.HandleFunc("/posts", postHandler.GetMyPosts)
	mux.HandleFunc("/posts/get", postHandler.GetPostByID)
	mux.HandleFunc("/posts/update", postHandler.UpdatePost)
	mux.HandleFunc("/posts/delete", postHandler.DeletePost)

	mux.HandleFunc("/comments/create", commentHandler.CreateComment)
	mux.HandleFunc("/comments", commentHandler.GetCommentsByPostID)

	fmt.Print("Server is running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
