package main


import (

	"log"

	"net/http"



	"rathena-web-gateway/server"

)





func main(){



	//
	// WebSocket入口
	//

	http.HandleFunc(
		"/ws",
		server.Handler,
	)




	log.Println(
		"Gateway running on :8080",
	)





	err :=
	http.ListenAndServe(
		":8080",
		nil,
	)



	if err!=nil {


		log.Fatal(
			err,
		)

	}


}