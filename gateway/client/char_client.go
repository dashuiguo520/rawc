package client

import (
	"encoding/binary"
	"log"
	"net"
)

type CharClient struct {
	Conn net.Conn

	AccountID uint32
	Login1    uint32
	Login2    uint32
	Sex       byte
}


// 连接 char-server
func ConnectCharServer(
	account uint32,
	login1 uint32,
	login2 uint32,
	sex byte,
) (*CharClient,error){

	conn,err:=net.Dial(
		"tcp",
		"127.0.0.1:6121",
	)

	if err!=nil{
		return nil,err
	}


	c:=&CharClient{
		Conn:conn,
		AccountID:account,
		Login1:login1,
		Login2:login2,
		Sex:sex,
	}


	// char server 登录包
	c.sendLogin()


	return c,nil
}



func(c *CharClient)sendLogin(){

	buf:=make([]byte,17)

	binary.LittleEndian.PutUint16(
		buf[0:2],
		0x0065,
	)

	binary.LittleEndian.PutUint32(
		buf[2:6],
		c.AccountID,
	)

	binary.LittleEndian.PutUint32(
		buf[6:10],
		c.Login1,
	)

	binary.LittleEndian.PutUint32(
		buf[10:14],
		c.Login2,
	)


	buf[14]=c.Sex

	buf[15]=1
	buf[16]=0


	c.Conn.Write(buf)


	log.Printf(
		"CHAR LOGIN SEND %x",
		buf,
	)
}


//读取char-server
func(c *CharClient)ReadPacket()([]byte,error){

	header:=make([]byte,4)

	_,err:=c.Conn.Read(header)

	if err!=nil{
		return nil,err
	}


	packetID:=binary.LittleEndian.Uint16(header[0:2])


	length:=4


	if packetID==0x006b{
		length=int(binary.LittleEndian.Uint16(header[2:4]))
	}


	body:=make([]byte,length-4)

	if len(body)>0{

		_,err=c.Conn.Read(body)

		if err!=nil{
			return nil,err
		}

	}


	packet:=append(header,body...)


	log.Printf(
		"CHAR PACKET ID=%04x SIZE=%d DATA=%x",
		packetID,
		len(packet),
		packet,
	)


	return packet,nil
}



func ParseCharList(data []byte) []map[string]interface{} {

	result := make([]map[string]interface{}, 0)


	if len(data) < 4 {

		return result

	}



	packetID := binary.LittleEndian.Uint16(
		data[0:2],
	)



	if packetID != 0x006b {


		log.Printf(
			"NOT HC_ACCEPT_ENTER PACKET=%04x",
			packetID,
		)


		return result

	}



	packetLength := binary.LittleEndian.Uint16(
		data[2:4],
	)


	log.Printf(
		"HC_ACCEPT_ENTER LENGTH=%d",
		packetLength,
	)



	/*
	
	这里下一步解析 CHARACTER_INFO

	当前先返回空角色列表

	*/


	return result
}