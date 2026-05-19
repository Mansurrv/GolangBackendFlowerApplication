package server

import (
	"context"
	"net"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type ReadinessDeps struct {
	MongoClient *mongo.Client
	GRPCPort    string
}

func AddReadinessRoutes(r *gin.Engine, deps ReadinessDeps) {
	r.GET("/readyz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 1*time.Second)
		defer cancel()

		if deps.MongoClient == nil {
			c.JSON(503, gin.H{"status": "not_ready", "error": "mongo client is nil"})
			return
		}
		if err := deps.MongoClient.Ping(ctx, readpref.Primary()); err != nil {
			c.JSON(503, gin.H{"status": "not_ready", "error": "mongo ping failed", "detail": err.Error()})
			return
		}

		if deps.GRPCPort != "" {
			d := net.Dialer{Timeout: 500 * time.Millisecond}
			conn, err := d.DialContext(ctx, "tcp", "127.0.0.1:"+deps.GRPCPort)
			if err != nil {
				c.JSON(503, gin.H{"status": "not_ready", "error": "grpc port not listening", "detail": err.Error()})
				return
			}
			_ = conn.Close()
		}

		c.JSON(200, gin.H{"status": "ready"})
	})
}
