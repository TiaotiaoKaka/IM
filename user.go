package main

import (
	"net"
	"strings"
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
	if msg == "who" {
		this.server.mapLock.Lock()
		for _, u := range this.server.OnlineMap {
			onlineMsg := "[" + u.Addr + "]" + u.Name + ":在线"
			this.SendMessage(onlineMsg) //若是客户端读取太慢此时会阻塞一切读写在线表的功能
			//因此可以先复制用户列表，解锁后再发送，消息发送统一通过用户发送队列处理
		}
		this.server.mapLock.Unlock()
	} else if len(msg) >= 7 && msg[:7] == "rename|" {
		newName := msg[7:]
		if strings.TrimSpace(newName) == "" {
			this.SendMessage("用户名不能为空")
			return
		}
		this.server.mapLock.Lock()
		_, exist := this.server.OnlineMap[newName]
		if exist == false {
			delete(this.server.OnlineMap, this.Name)
			this.Name = newName
			this.server.OnlineMap[this.Name] = this
			this.server.mapLock.Unlock()
			this.SendMessage("你已修改用户名为" + this.Name)
		} else {
			this.server.mapLock.Unlock()
			this.SendMessage("用户名已存在")
		}
	} else {
		this.server.BroadCast(this, msg)
	}
}

func (this *User) SendMessage(msg string) {
	this.conn.Write([]byte(msg + "\n"))
}

// 监听当前user channel的方法，一旦有消息就使用conn 直接发送给对应的客户端
func (this *User) ListenMessage() {
	for {
		msg, ok := <-this.C
		//应该检测是否用户的C还存在，若是被服务端停掉，则这里读出false就要停止用户go程
		if ok == false {
			return
		}
		this.conn.Write([]byte(msg + "\n"))
	}
}
