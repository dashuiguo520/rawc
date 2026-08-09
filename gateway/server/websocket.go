package server

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/websocket"

	"rathena-web-gateway/client"
)


var upgrader = websocket.Upgrader{

	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}



type WSMessage struct {

	Type string `json:"type"`

	Username string `json:"username"`

	Password string `json:"password"`
}



func HandleWebSocket(w http.ResponseWriter,r *http.Request){


	ws,err:=upgrader.Upgrade(w,r,nil)

	if err!=nil{
		return
	}


	defer ws.Close()


	log.Println("Web client connected")


	for {


		_,msg,err:=ws.ReadMessage()

		if err!=nil{
			log.Println("websocket closed")
			return
		}



		var req WSMessage


		err=json.Unmarshal(msg,&req)

		if err!=nil{
			continue
		}



		if req.Type=="login" {


			handleLogin(
				ws,
				req.Username,
				req.Password,
			)

		}

	}

}






func handleLogin(
	ws *websocket.Conn,
	username string,
	password string,
){



	// =====================
	// Login Server
	// =====================


	loginResult,err:=client.Login(
		username,
		password,
	)


	if err!=nil{


		ws.WriteJSON(map[string]interface{}{

			"type":"login_failed",

			"msg":err.Error(),

		})


		return

	}



	log.Printf(
		"Login success account=%d login1=%d login2=%d",
		loginResult.AccountID,
		loginResult.Login1,
		loginResult.Login2,
	)



	ws.WriteJSON(map[string]interface{}{

		"type":"login_success",

	})




	// =====================
	// Char Server
	// =====================


	charClient,err:=client.ConnectCharServer(

		loginResult.AccountID,

		loginResult.Login1,

		loginResult.Login2,

		loginResult.Sex,

	)



	if err!=nil{


		log.Println(
			"char connect error:",
			err,
		)


		ws.WriteJSON(map[string]interface{}{

			"type":"char_failed",

			"msg":err.Error(),

		})


		return

	}



	log.Println(
		"Connected char-server",
	)



	// ===========================
	// 等待 HC_ACCEPT_ENTER
	// ===========================


	packet,err:=charClient.ReadPacket()


	if err!=nil{


		log.Println(
			"char read error:",
			err,
		)


		return

	}



	if len(packet)>=2{


		id :=
			uint16(packet[0]) |
			uint16(packet[1])<<8


		switch id{


		case 0x006b:


			log.Println(
				"Receive character list",
			)



			chars:=client.ParseCharList(packet)



			ws.WriteJSON(map[string]interface{}{

				"type":"char_list",

				"characters":chars,

			})




		case 0x006c:


			log.Println(
				"CHAR REFUSE ENTER",
			)


			ws.WriteJSON(map[string]interface{}{

				"type":"char_failed",

				"msg":"HC_REFUSE_ENTER",

			})


		default:


			log.Printf(
				"Unknown char packet %04x",
				id,
			)

		}


	}


}