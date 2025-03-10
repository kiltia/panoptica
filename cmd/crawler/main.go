package main

import (
	"crawler/internal/server"
	_ "go.uber.org/automaxprocs"
)

//	@title	Web Crawler
//	@version

//	@securityDefinitions.apikey	ApiKeyAuth
//	@in							query
//	@name						api_key

func main() {
	server.Launch()
}
