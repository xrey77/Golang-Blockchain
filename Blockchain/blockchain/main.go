package main

import (
	"blockchain/chain"
	auth "blockchain/middleware/auth"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/contrib/static"
	"github.com/gin-gonic/gin"
	"go.etcd.io/bbolt"
)

func init() {
	db, err := bbolt.Open("blockchain.db", 0600, &bbolt.Options{
		ReadOnly: true,
		Timeout:  2 * time.Second,
	})
	if err != nil {
		log.Fatalf("open blockchain.db: %v", err)
	}
	defer db.Close()

	err = db.View(func(tx *bbolt.Tx) error {
		return tx.ForEach(func(bucketName []byte, b *bbolt.Bucket) error {
			fmt.Printf("=== Bucket: %s ===\n", bucketName)
			return b.ForEach(func(k, v []byte) error {
				var pretty bytes.Buffer
				if json.Indent(&pretty, v, "  ", "  ") == nil {
					fmt.Printf("key: %s\nvalue:\n  %s\n\n", k, pretty.String())
				} else {
					fmt.Printf("key: %s | value: %q\n", k, v)
				}
				return nil
			})
		})
	})
	if err != nil {
		log.Fatalf("read blockchain.db: %v", err)
	}
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://127.0.0.1:5000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD"},
		AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.Use(static.Serve("/", static.LocalFile("templates", true)))
	router.Static("/assets", "./assets")

	// Replace with your actual constructor in package chain
	// bc := chain.NewBlockchain()
	bc, err := chain.OpenBlockchain("blockchain.db")
	if err != nil {
		log.Fatalf("failed to open blockchain db: %v", err)
	}
	defer bc.Close()

	router.POST("/auth/signup", auth.Register(bc))

	host := "http://127.0.0.1"
	port := "5000"
	address := fmt.Sprintf("%s:%s", host, port)
	log.Print("Listening to ", address)

	if err := router.Run(":5000"); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
