package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/srv-api/middlewares/middlewares"
	"github.com/srv-api/pos/configs"
	h_history "github.com/srv-api/pos/handlers/history"
	h_pos "github.com/srv-api/pos/handlers/pos"
	r_history "github.com/srv-api/pos/repositories/history"
	r_pos "github.com/srv-api/pos/repositories/pos"
	s_history "github.com/srv-api/pos/services/history"
	s_pos "github.com/srv-api/pos/services/pos"
)

var (
	DB   = configs.InitDB()
	JWT  = middlewares.NewJWTService()
	posR = r_pos.NewPosRepository(DB)
	posS = s_pos.NewPosService(posR, JWT)
	posH = h_pos.NewPosHandler(posS)

	historyR = r_history.NewHistoryRepository(DB)
	historyS = s_history.NewHistoryService(historyR, JWT)
	historyH = h_history.NewHistoryHandler(historyS)
)

func New() *echo.Echo {
	e := echo.New()

	pos := e.Group("/pos", middlewares.AuthorizeJWT(JWT))
	{
		pos.POST("/create/paid", posH.Paid)
		pos.POST("/create/unpaid", posH.Unpaid)
		pos.PUT("/update/:id", posH.Update)
		pos.GET("/:id", posH.GetById)
		pos.GET("/requirement", posH.Requirement)
	}

	history := e.Group("/pos", middlewares.AuthorizeJWT(JWT))
	{
		history.GET("/history/pagination", historyH.Get)
		history.GET("/history/:id", historyH.GetById)
	}

	return e
}
