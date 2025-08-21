package main

import (
	"InnerNetwork/Utils"
	"log"
	"net"
	"strconv"
	"sync"
	"time"
)

const (
	ControllerAddress = "0.0.0.0:8009"
	TunnelAddress     = "0.0.0.0:8008"
	VisitAddress      = "0.0.0.0:8007"
)

var (
	ClientConn         net.Conn
	ConnectionPool     map[string]*ConnMatch
	ConnectionPoolLock sync.RWMutex
)

type ConnMatch struct {
	AddressTime time.Time
	Accept      *net.TCPConn
}

func main() {
	// 初始化 连接池
	ConnectionPool = make(map[string]*ConnMatch, 32)
	go createControlChannel() // 服务端开启 监听 连接通道请求
	go acceptUserRequest()    // 服务端开启 监听 用户请求
	go acceptClientRequest()  // 服务端开启 监听 客户端请求
	// 清空连接池
	cleanConnectionPoll()
}

// createControlChannel 创建一个控制通道，用于传递控制消息，心跳 + 连接请求
func createControlChannel() {
	tcpListener, err := Utils.CreateTCPListener(ControllerAddress)
	if err != nil {
		log.Println(err)
	}

	log.Println("已监听" + ControllerAddress)
	for {
		tcpConn, err := tcpListener.Accept()
		if err != nil {
			log.Println(err)
			continue
		}
		log.Println("新连接" + tcpConn.RemoteAddr().String())
		// 如果当前已经有一个客户端存在，丢弃这个连接
		if ClientConn != nil {
			tcpConn.Close()
		} else {
			ClientConn = tcpConn
			go keepAlive()
		}
	}
}

// keepAlive 客户端保持一个心跳机制
func keepAlive() {
	go func() {
		for {
			if ClientConn == nil {
				return
			}
			_, err := ClientConn.Write(([]byte)(Utils.KeepAlive + "\n"))
			if err != nil {
				log.Println("已断开连接", ClientConn.RemoteAddr())
				ClientConn = nil
				return
			}
			// 定时
			time.Sleep(time.Second * 3)
		}
	}()
}

// 监听来自用户的请求
func acceptUserRequest() {
	tcpListener, err := Utils.CreateTCPListener(VisitAddress)
	if err != nil {
		log.Println(err)
	}
	defer tcpListener.Close()
	for {
		tcpConn, err := tcpListener.AcceptTCP()
		if err != nil {
			log.Println(err)
			continue
		}
		addConn2Pool(tcpConn)
		sendMessage(Utils.NewConnection + "\n")
	}
}

// 用户连接放入连接池
func addConn2Pool(tcpConn *net.TCPConn) {
	ConnectionPoolLock.Lock()         // 加锁
	defer ConnectionPoolLock.Unlock() // 解锁

	now := time.Now()
	ConnectionPool[strconv.FormatInt(now.UnixNano(), 10)] = &ConnMatch{now, tcpConn}
}

// 发送消息给客户端	公网服务 --> 内网服务客户端
func sendMessage(message string) {
	if ClientConn == nil {
		log.Println("无连接的客户端")
		return
	}
	_, err := ClientConn.Write([]byte(message))
	if err != nil {
		log.Println("发送消息异常", message)
	}
}

// 接收客户端的请求并建立 隧道
func acceptClientRequest() {
	tcpListener, err := Utils.CreateTCPListener(TunnelAddress)
	if err != nil {
		log.Println(err)
	}
	defer tcpListener.Close()

	for {
		tcpConn, err := tcpListener.AcceptTCP()
		if err != nil {
			log.Println(err)
			continue
		}
		go establishTunnel(tcpConn)
	}
}

func establishTunnel(tcpConn *net.TCPConn) {
	ConnectionPoolLock.Lock()
	defer ConnectionPoolLock.Unlock()

	for ker, connMatch := range ConnectionPool {
		if connMatch.Accept != nil {
			go Utils.ProcessJoin(connMatch.Accept, tcpConn)
			delete(ConnectionPool, ker)
			return
		}
	}
	tcpConn.Close()
}

// 清空 conn 连接池
func cleanConnectionPoll() {
	for {
		ConnectionPoolLock.Lock()
		for key, connMatch := range ConnectionPool {
			if time.Now().Sub(connMatch.AddressTime) > time.Second*10 {
				_ = connMatch.Accept.Close()
				delete(ConnectionPool, key)
			}
		}
		ConnectionPoolLock.Unlock()
		time.Sleep(time.Second * 5)
	}
}
