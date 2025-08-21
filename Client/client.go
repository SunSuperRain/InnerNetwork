package main

import (
	"InnerNetwork/Utils"
	"bufio"
	"io"
	"log"
	"net"
)

var (
	LocalServerAddress      = "127.0.0.1:32768"
	RemoteIP                = "111.111.111.111"
	RemoteControllerAddress = RemoteIP + ":8009" // 远程控制服务（心跳机制）
	RemoteServerAddress     = RemoteIP + ":8008" // 隧道通道 （转发传输信息）
)

func main() {
	tcpConn, err := Utils.CreateTCPConn(RemoteControllerAddress)
	if err != nil {
		log.Println(err)
	}
	log.Println("已连接" + RemoteControllerAddress)

	reader := bufio.NewReader(tcpConn)

	for {
		line, err := reader.ReadString('\n')
		if err != nil || err == io.EOF {
			break
		}

		// 新连接出现时 新建一个 tcp 连接
		if line == Utils.NewConnection+"\n" {
			go connectLocalAndRemote()
		}
	}

	log.Println("已断开" + RemoteControllerAddress)

}

/*
连接远程和本地服务器
*/
func connectLocalAndRemote() {
	local := connectionLocal()
	remote := connectionRemote()

	if local != nil && remote != nil {
		Utils.ProcessJoin(local, remote)
	} else {
		if local != nil {
			local.Close()
		}
		if remote != nil {
			remote.Close()
		}
	}
}

func connectionLocal() *net.TCPConn {
	tcpConn, err := Utils.CreateTCPConn(LocalServerAddress)
	if err != nil {
		log.Println("连接本地服务器失败" + err.Error())
	}
	return tcpConn
}

func connectionRemote() *net.TCPConn {
	tcpConn, err := Utils.CreateTCPConn(RemoteControllerAddress)
	if err != nil {
		log.Println("连接远程服务器失败" + err.Error())
	}
	return tcpConn
}
