package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type CacheMap struct {
	Cache map[string]ResponseStruct
}
type ResponseStruct struct {
	Data interface{}
}
type RequestStruct struct {
	Request string
}

var Mapping CacheMap

func ProxyHandler(ctx *gin.Context) {

	id := ctx.Param("id")
	url := fmt.Sprintf("http://localhost:8089/get-mock-data/%s", id)
	if Mapping.Cache == nil {
		Mapping.Cache = make(map[string]ResponseStruct)
	}
	if _, ok := Mapping.Cache[id]; !ok {
		response, err := http.Get(url)
		if err != nil {
			log.Println("The error in getting reponse from main server : ", err)
		}
		resp, err := json.Marshal(response)
		if err != nil {
			log.Println("The error in marshalling json is : ", err)
		}
		Mapping.Cache[id] = ResponseStruct{Data: resp}
		ctx.JSON(http.StatusOK, gin.H{"data": Mapping.Cache[id]})
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Cache Response", "data": Mapping.Cache[id]})

}
func Run() {
	r := gin.Default()
	r.Use(cors.Default())
	r.GET("/get-data-proxy/:id", ProxyHandler)

	r.Run(":3000")
}

func main() {
	Run()
}
