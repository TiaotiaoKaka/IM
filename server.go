package main

import (
	"fmt"
	"net"
	"sync"
	"time"
)

type Server struct {
	Ip        string
	Port      int
	OnlineMap map[string]*User //在线用户表
	mapLock   sync.RWMutex     //读写锁
	Message   chan string
}

func NewServer(ip string, port int) *Server {
	server := &Server{
		Ip:        ip,
		Port:      port,
		OnlineMap: make(map[string]*User),
		Message:   make(chan string),
	}

	return server
}

func (this *Server) ListenMessage() {
	for {
		msg, _ := <-this.Message
		this.mapLock.Lock()
		for _, v := range this.OnlineMap {
			go func(user *User, message string) {
				user.C <- message
			}(v, msg)

		}
		this.mapLock.Unlock()
	}
}

func (this *Server) BroadCast(user *User, msg string) {
	sendMsg := "[" + user.Addr + "]" + user.Name + ":" + msg + "\n"
	this.Message <- sendMsg
}

func (this *Server) Handler(conn net.Conn) {
	user := NewUser(conn, this)
	//读写锁
	user.Online()
	onlineTag := make(chan bool)
	go func() {
		buff := make([]byte, 4096)
		for {
			n, err := conn.Read(buff)
			if n == 0 {
				user.Offline()
				return
			}
			if err != nil {
				fmt.Println("conn read err:", err)
				return
			}
			msg := string(buff[0 : n-1])
			user.DoMessage(msg)
			onlineTag <- true
		}
	}()
	for {
		select {
		case <-onlineTag:
			//只要触发此条件，循环就会重新开始，重新开始强踢倒计时
		case <-time.After(time.Second * 10):
			user.SendMessage("你被踢出！")
			this.mapLock.Lock()
			delete(this.OnlineMap, user.Name)
			this.mapLock.Unlock()
			close(user.C)
			conn.Close()
			return

		} //超时强踢

	}
	//go程不存在父子绑定关系，不存在说哪个go程或者函数结束，会导致它内部派出的go程结束，main除外
}
func (this *Server) Start() {
	//socket listening
	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", this.Ip, this.Port))

	if err != nil {
		fmt.Println("net.Listen err:", err)
		return
	}
	go this.ListenMessage()
	defer listener.Close()
	for {
		//监听用户上线状态
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("listener accept err:", err)
			continue
		}
		//用户上线，创建并启动用户工作协程
		go this.Handler(conn)

	}
}
