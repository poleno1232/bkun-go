package routes

import (
	"App/internal/db"
	"App/internal/fields"
	"App/internal/filters"
	"App/internal/http/local_err"
	"App/internal/http/middlewares"
	"App/internal/http/requests"
	"App/internal/http/responses"
	"App/internal/repositories"
	"App/internal/services"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

type QuestHandler struct {
	manager   *db.Manager
	repos     *repositories.Repositories
	services2 *services.Services
}

func addQuestRoutes(
	rg *gin.RouterGroup,
	dbManager *db.Manager,
	repos *repositories.Repositories,
	services2 *services.Services,
) {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		_ = v.RegisterValidation("quest_status", func(fl validator.FieldLevel) bool {
			status, ok := fl.Field().Interface().(fields.QuestStatus)
			if !ok {
				return false
			}
			return status.IsValid()
		})
	}

	group := rg.Group("/quests")
	handler := &QuestHandler{
		manager:   dbManager,
		repos:     repos,
		services2: services2,
	}

	group.GET("", handler.index)
	group.GET("/:quest", handler.show)

	protected := group.Group("")
	protected.Use(middlewares.AuthMiddleware(services2.Auth, dbManager))
	protected.POST("", handler.create)
	protected.PUT("/:quest", handler.update)
}

func (handler *QuestHandler) show(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("quest"))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Incorrect quest id"})
		return
	}

	quest, err := handler.repos.Quests.Get(c, int64(id))
	if err != nil {
		if errors.Is(err, local_err.ErrNotFound) {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "quest not found"})

			return
		}

		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})

		return
	}

	c.JSON(http.StatusOK, responses.MakeQuestResponse(quest))
}

func (handler *QuestHandler) index(c *gin.Context) {
	var filter filters.QuestFilter
	err := c.ShouldBindQuery(&filter)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid filter"})
		return
	}

	//TODO: когда права будут добавлены, исправить на проверку на админа
	result, err := handler.repos.Quests.GetPaginated(c, filter, repositories.ScopeAvailable)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	paginated := responses.MapPage(*result, responses.MakeQuestResponse)
	c.JSON(http.StatusOK, paginated)
}
func (handler *QuestHandler) create(c *gin.Context) {
	var req *requests.QuestRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	user, err := middlewares.GetCurrentUser(c)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "JWT token supplied, but never used"})
		return
	}
	req.UserID = user.ID

	quest, err := handler.services2.Quest.Create(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, local_err.ErrUnauthorized) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, responses.MakeQuestResponse(quest))
}

func (handler *QuestHandler) update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("quest"))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Incorrect quest id"})
		return
	}
	user, err := middlewares.GetCurrentUser(c)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req *requests.QuestUpdateRequest
	err = c.ShouldBindJSON(&req)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	quest, err := handler.services2.Quest.Update(c.Request.Context(), uint(id), user.ID, req)

	c.JSON(http.StatusOK, responses.MakeQuestResponse(quest))
}
