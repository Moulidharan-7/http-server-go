package main

import (
	"fmt"
	"net"
)

func main() {
	ls, err := net.Listen("tcp", ":9090")
	if err != nil {
		panic(err)
	}

	for {
		con, err := ls.Accept()
		if err != nil {
			continue
		}
		buf := make([]byte, 1024)
		n, _ := con.Read(buf)
		fmt.Println(string(buf[:n]))
		body := "Hello"
		res := fmt.Sprintf("HTTP/1.1 200 Ok\r\nContent-Length: %d\r\n\r\n%s", len(body), body)
		con.Write([]byte(res))

		con.Close()

	}
}
