package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/siddiq24/Day-Two-Intermediate/internal/handlers"
	middlewares "github.com/siddiq24/Day-Two-Intermediate/internal/midlewares"
)

func SetupRouter(db *pgxpool.Pool) *gin.Engine {
	r := gin.Default()

	r.Use(middlewares.CORSMiddleware())

	bookHandler := handlers.NewBookHandler(db)

	r.PATCH("/books/:id", bookHandler.UpdateBook)

	return r
}
