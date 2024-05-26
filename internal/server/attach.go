package server

import (
	"github.com/gin-gonic/gin"
)

type RouteInfo struct {
	Path    string
	Handler gin.HandlerFunc
}

/*
Registeres routes in the gin.Engine.
*/
func AttachRoutes(
	r *gin.Engine,
	routes map[string][]RouteInfo,
) {
	for verb, routes := range routes {
		for _, route := range routes {
			r.Handle(verb, route.Path, route.Handler)
		}
	}
}
