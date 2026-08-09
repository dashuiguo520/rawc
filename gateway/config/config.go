package config



type Config struct {


	// Login Server

	LoginServer string

	LoginPort string



	// Char Server

	CharServer string

	CharPort string



	// Map Server

	MapServer string

	MapPort string

}




var Server = Config{


	LoginServer:
	"127.0.0.1",


	LoginPort:
	"6900",



	CharServer:
	"127.0.0.1",


	CharPort:
	"6121",



	MapServer:
	"127.0.0.1",


	MapPort:
	"5121",

}