package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func hello(c *gin.Context) {
	c.String(http.StatusOK, "Hello from Sevalla")
}

func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

func version(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"version": buildVersion,
		"commit":  buildCommit,
		"built":   buildTime,
	})
}
