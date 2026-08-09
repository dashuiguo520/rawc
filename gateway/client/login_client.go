package client

import (
	"encoding/binary"
	"errors"
	"log"
)


type LoginResponse struct {

	Success bool

	AccountID uint32

	LoginID1 uint32

	LoginID2 uint32

	Sex byte
}



func decodeLoginResponse(
	data []byte,
)(*LoginResponse,error){


	if len(data)<17 {

		return nil,
		errors.New(
			"invalid login response",
		)

	}


	packetID :=
	binary.LittleEndian.Uint16(
		data[2:4],
	)


	log.Printf(
		"LOGIN PACKET ID=0x%04x",
		packetID,
	)



	switch packetID {


	case 0x00e0:


		result :=
		&LoginResponse{}


		result.Success=true



		result.LoginID1 =
		binary.LittleEndian.Uint32(
			data[4:8],
		)



		result.AccountID =
		binary.LittleEndian.Uint32(
			data[8:12],
		)



		result.LoginID2 =
		binary.LittleEndian.Uint32(
			data[12:16],
		)



		// rAthena sex
		result.Sex =
		data[16]



		log.Printf(
			"LOGIN SUCCESS account=%d login1=%d login2=%d sex=%d",
			result.AccountID,
			result.LoginID1,
			result.LoginID2,
			result.Sex,
		)



		return result,nil



	case 0x083e:


		return nil,
		errors.New(
			"login failed",
		)



	default:

		return nil,
		errors.New(
			"unknown login packet",
		)

	}

}