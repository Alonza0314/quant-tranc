package internal

import (
	"net/http"

	"github.com/Alonza0314/quant-tranc/web/backend/model"
	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

func (b *backend) getStrategyRoutes() util.Routes {
	return util.Routes{
		{Name: "GetHistoryStatus", Method: http.MethodGet, Pattern: "/history/status", HandlerFunc: withLogging("GetHistoryStatus", b.StgLog, b.handleGetHistoryStatus)},
		{Name: "GetStrategies", Method: http.MethodGet, Pattern: "/strategies", HandlerFunc: withLogging("GetStrategies", b.StgLog, b.handleGetStrategies)},
		{Name: "SimulateStrategy", Method: http.MethodPost, Pattern: "/strategies/:id/simulate", HandlerFunc: withLogging("SimulateStrategy", b.StgLog, b.handleSimulateStrategy)},
		{Name: "GetSettings", Method: http.MethodGet, Pattern: "/settings", HandlerFunc: withLogging("GetSettings", b.StgLog, b.handleGetSettings)},
		{Name: "PutSettings", Method: http.MethodPut, Pattern: "/settings", HandlerFunc: withLogging("PutSettings", b.StgLog, b.handlePutSettings)},
		{Name: "GetRecommendations", Method: http.MethodGet, Pattern: "/recommendations", HandlerFunc: withLogging("GetRecommendations", b.StgLog, b.handleGetRecommendations)},
		{Name: "GetSignalDetail", Method: http.MethodGet, Pattern: "/recommendations/:strategyId/:code", HandlerFunc: withLogging("GetSignalDetail", b.StgLog, b.handleGetSignalDetail)},
		{Name: "GetHoldings", Method: http.MethodGet, Pattern: "/holdings", HandlerFunc: withLogging("GetHoldings", b.StgLog, b.handleGetHoldings)},
		{Name: "AddHolding", Method: http.MethodPost, Pattern: "/holdings", HandlerFunc: withLogging("AddHolding", b.StgLog, b.handleAddHolding)},
		{Name: "DeleteHolding", Method: http.MethodDelete, Pattern: "/holdings/:id", HandlerFunc: withLogging("DeleteHolding", b.StgLog, b.handleDeleteHolding)},
	}
}

func respond(c *gin.Context, response any, errDetail *model.ErrorDetail) {
	if errDetail != nil {
		c.JSON(errDetail.HttpStatus, gin.H{"message": errDetail.Detail})
		return
	}
	c.JSON(http.StatusOK, response)
}

func (b *backend) handleGetHistoryStatus(c *gin.Context) {
	respond(c, b.Processor.GetHistoryStatus(), nil)
}

func (b *backend) handleGetStrategies(c *gin.Context) {
	respond(c, b.Processor.GetStrategies(), nil)
}

func (b *backend) handleSimulateStrategy(c *gin.Context) {
	var req model.RequestSimulate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "模擬參數不正確"})
		return
	}
	response, errDetail := b.Processor.Simulate(c.Param("id"), &req)
	respond(c, response, errDetail)
}

func (b *backend) handleGetSettings(c *gin.Context) {
	response, errDetail := b.Processor.GetSettings()
	respond(c, response, errDetail)
}

func (b *backend) handlePutSettings(c *gin.Context) {
	var req model.Settings
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "設定格式不正確"})
		return
	}
	response, errDetail := b.Processor.PutSettings(&req)
	respond(c, response, errDetail)
}

func (b *backend) handleGetRecommendations(c *gin.Context) {
	response, errDetail := b.Processor.GetRecommendations()
	respond(c, response, errDetail)
}

func (b *backend) handleGetHoldings(c *gin.Context) {
	response, errDetail := b.Processor.GetHoldings()
	respond(c, response, errDetail)
}

func (b *backend) handleAddHolding(c *gin.Context) {
	var req model.RequestHolding
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "持股資料不完整：代號、策略、日期、價格、股數都要填"})
		return
	}
	response, errDetail := b.Processor.AddHolding(&req)
	respond(c, response, errDetail)
}

func (b *backend) handleDeleteHolding(c *gin.Context) {
	if errDetail := b.Processor.RemoveHolding(c.Param("id")); errDetail != nil {
		respond(c, nil, errDetail)
		return
	}
	c.Status(http.StatusNoContent)
}

func (b *backend) handleGetSignalDetail(c *gin.Context) {
	response, errDetail := b.Processor.GetSignalDetail(c.Param("strategyId"), c.Param("code"))
	respond(c, response, errDetail)
}
