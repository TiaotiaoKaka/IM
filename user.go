package main

import (
	"net"
)

type User struct {
	Name   string
	Addr   string
	C      chan string
	conn   net.Conn //只有内部使用
	server *Server
}

func NewUser(conn net.Conn, server *Server) *User {
	userAddr := conn.RemoteAddr().String()

	user := &User{
		Name:   userAddr,
		Addr:   userAddr,
		C:      make(chan string),
		conn:   conn,
		server: server,
	}
	//启动监听当前user channel,然后写入客户端
	go user.ListenMessage()

	return user
	//localAddr()和remoteAddr()的区别
}
func (this *User) Online() {
	this.server.mapLock.Lock()
	this.server.OnlineMap[this.Name] = this
	this.server.mapLock.Unlock()
	this.server.BroadCast(this, "已上线")
}

func (this *User) Offline() {
	this.server.mapLock.Lock()
	delete(this.server.OnlineMap, this.Name)
	this.server.mapLock.Unlock()
	this.server.BroadCast(this, "已下线")
}

func (this *User) DoMessage(msg string) {
	this.server.BroadCast(this, msg)
}

// 监听当前user channel的方法，一旦有消息就使用conn 直接发送给对应的客户端
func (this *User) ListenMessage() {
	for {
		msg, _ := <-this.C
		this.conn.Write([]byte(msg + "\n"))
	}
}
