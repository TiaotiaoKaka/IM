package main

import (
	"bufio"
	"net"
	"strings"
	"testing"
	"time"
)

func TestRename(t *testing.T) {
	s := NewServer("127.0.0.1", 0)
	conn, client := net.Pipe()
	defer conn.Close()
	defer client.Close()
	u := &User{Name: "old", Addr: "addr", conn: conn, server: s}
	other := &User{Name: "taken"}
	s.OnlineMap[u.Name] = u
	s.OnlineMap[other.Name] = other
	reader := bufio.NewReader(client)
	for _, tc := range []struct{ command, reply, name string }{
		{"rename|alice", "你已修改用户名为alice", "alice"},
		{"rename|taken", "用户名已存在", "alice"},
		{"rename|alice", "用户名已存在", "alice"},
		{"rename|", "用户名不能为空", "alice"},
		{"rename|   ", "用户名不能为空", "alice"},
		{"rename|小明", "你已修改用户名为小明", "小明"},
	} {
		t.Run(tc.command, func(t *testing.T) {
			done := make(chan struct{})
			go func() { u.DoMessage(tc.command); close(done) }()
			client.SetReadDeadline(time.Now().Add(time.Second))
			line, err := reader.ReadString('\n')
			if err != nil {
				t.Fatal(err)
			}
			if strings.TrimSuffix(line, "\n") != tc.reply {
				t.Fatalf("回复=%q，期望=%q", line, tc.reply)
			}
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("命令处理未结束")
			}
			if !s.mapLock.TryLock() {
				t.Fatal("命令处理后未释放用户表锁")
			}
			defer s.mapLock.Unlock()
			if u.Name != tc.name || s.OnlineMap[tc.name] != u || len(s.OnlineMap) != 2 || s.OnlineMap["taken"] != other {
				t.Fatalf("改名后用户表不一致：name=%q, map=%v", u.Name, s.OnlineMap)
			}
		})
		if t.Failed() {
			return
		}
	}
}
