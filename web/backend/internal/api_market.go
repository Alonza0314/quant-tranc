package internal

import (
	"net/http"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

func (b *backend) getMarketRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "GetQuotes",
			Method:      http.MethodGet,
			Pattern:     "/quotes",
			HandlerFunc: withLogging("GetQuotes", b.MktLog, b.handleGetQuotes),
		},
		{
			Name:        "GetMarketOverview",
			Method:      http.MethodGet,
			Pattern:     "/market/overview",
			HandlerFunc: withLogging("GetMarketOverview", b.MktLog, b.handleGetMarketOverview),
		},
		{
			Name:        "GetStockDetail",
			Method:      http.MethodGet,
			Pattern:     "/stocks/:code",
			HandlerFunc: withLogging("GetStockDetail", b.MktLog, b.handleGetStockDetail),
		},
		{
			Name:        "GetStockIntraday",
			Method:      http.MethodGet,
			Pattern:     "/stocks/:code/intraday",
			HandlerFunc: withLogging("GetStockIntraday", b.MktLog, b.handleGetStockIntraday),
		},
	}
}

func (b *backend) handleGetQuotes(c *gin.Context) {
	response, errDetail := b.Processor.GetQuotes(c.Request.Context(), c.Query("codes"))
	if errDetail != nil {
		c.JSON(errDetail.HttpStatus, gin.H{"message": errDetail.Detail})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (b *backend) handleGetMarketOverview(c *gin.Context) {
	response, errDetail := b.Processor.GetMarketOverview(c.Request.Context())
	if errDetail != nil {
		c.JSON(errDetail.HttpStatus, gin.H{"message": errDetail.Detail})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (b *backend) handleGetStockDetail(c *gin.Context) {
	response, errDetail := b.Processor.GetStockDetail(c.Request.Context(), c.Param("code"))
	if errDetail != nil {
		c.JSON(errDetail.HttpStatus, gin.H{"message": errDetail.Detail})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (b *backend) handleGetStockIntraday(c *gin.Context) {
	response, errDetail := b.Processor.GetStockIntraday(c.Request.Context(), c.Param("code"))
	if errDetail != nil {
		c.JSON(errDetail.HttpStatus, gin.H{"message": errDetail.Detail})
		return
	}

	c.JSON(http.StatusOK, response)
}
