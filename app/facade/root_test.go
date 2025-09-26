package main

import (
	"fmt"
	"github.com/cloudwego/hertz/pkg/app/server"
	"testing"
)

func TestRoute(t *testing.T) {
	h := server.New()
	v1 := h.Group("/api/v1")
	g1 := v1.Group("/")
	g1.GET("/g1", nil)
	g2 := v1.Group("/")
	g2.GET("/g2", nil)
	fmt.Println(g1.BasePath())
	fmt.Println(g2.BasePath())
}
