package Utils

import (
	"io"
	"log"
	"net"
)

const (
	KeepAlive     = "KEEP_ALIVE"
	NewConnection = "NEW_CONNECTION"
	NetworkType   = "tcp"
)

/*
	CreateTCPListener 监听 TCP 连接
	服务进行监听
*/

func CreateTCPListener(address string) (*net.TCPListener, error) {
	tcpAddr, err := net.ResolveTCPAddr(NetworkType, address)
	if err != nil {
		return nil, err
	}
	listenTCP, err := net.ListenTCP(NetworkType, tcpAddr)
	if err != nil {
		return nil, err
	}
	return listenTCP, err
}

/*
	CreateTCPConn 创建一个 TCP 连接
	客户端 连接
*/

func CreateTCPConn(address string) (*net.TCPConn, error) {
	tcpAddr, err := net.ResolveTCPAddr(NetworkType, address)
	if err != nil {
		return nil, err
	}
	tcpConn, err := net.DialTCP(NetworkType, nil, tcpAddr)
	if err != nil {
		return nil, err
	}
	return tcpConn, err
}

/*
	将 TCP-A 连接的数据 (请求的数据) 写入另一个 TCP-B 连接
	将 TCP-B 连接返回的数据 (处理后的数据) 写入 TCP-A 的连接中
	核心的功能 是 io.Copy
*/

func joinConn(local *net.TCPConn, remote *net.TCPConn) {
	defer local.Close()
	defer remote.Close()

	_, err := io.Copy(local, remote)
	if err != nil {
		log.Println(err)
		return
	}
}

/*
	多协程处理
*/

func ProcessJoin(local *net.TCPConn, remote *net.TCPConn) {
	go joinConn(local, remote)
	go joinConn(remote, local)
}
