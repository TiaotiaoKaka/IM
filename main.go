package main

func main() {
	server := NewServer("127.0.0.1", 4567)
	server.Start()
}
