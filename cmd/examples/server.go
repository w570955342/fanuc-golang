package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	// 1. 读取日志文件生成 map
	file, err := os.Open("cmd/examples/log.bak.txt") // 替换成你的文件名
	if err != nil {
		panic(err)
	}
	defer file.Close()

	sendReceiveMap := make(map[string]string)
	var lastSend string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if strings.Contains(line, "send:") {
			parts := strings.SplitN(line, "send:", 2)
			if len(parts) == 2 {
				lastSend = strings.ReplaceAll(strings.TrimSpace(parts[1]), " ", "")
			}
		} else if strings.Contains(line, "receive:") && lastSend != "" {
			parts := strings.SplitN(line, "receive:", 2)
			if len(parts) == 2 {
				receiveData := strings.ReplaceAll(strings.TrimSpace(parts[1]), " ", "")
				sendReceiveMap[lastSend] = receiveData
				lastSend = "" // 重置
			}
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println("Map loaded, entries:", len(sendReceiveMap))
	fmt.Printf("%+v\n", sendReceiveMap)
	sendReceiveMap["A0A0A0A00001010100020002"] = "A0A0A0A000050102016800080005000300200008000A00030003000300030001000100010000001102000000335E74C90000204D000100000003000300010001000100000000000200000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000"

	// 2. 启动 TCP Server
	listener, err := net.Listen("tcp", ":8193")
	if err != nil {
		panic(err)
	}
	defer listener.Close()
	fmt.Println("TCP server listening on :8193")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Accept error:", err)
			continue
		}

		go handleConn(conn, sendReceiveMap)
	}
}

func handleConn(conn net.Conn, m map[string]string) {
	defer conn.Close()
	buf := make([]byte, 4096)

	for {
		n, err := conn.Read(buf)
		if err != nil {
			fmt.Println("Connection closed")
			return
		}

		// 打印收到的原始二进制数据
		fmt.Printf("Received raw bytes (%d bytes): % X\n", n, buf[:n])

		// 将收到的字节转成16进制字符串（不带空格）用于匹配
		hexStr := strings.ToUpper(hex.EncodeToString(buf[:n]))
		fmt.Println("Received hex string:", hexStr)

		if val, ok := m[hexStr]; ok {
			fmt.Println("Match found, sending response...")
			binData, err := hex.DecodeString(val)
			if err != nil {
				fmt.Println("Hex decode error:", err)
				conn.Write([]byte("ERROR\n"))
				continue
			}
			_, _ = conn.Write(binData)
			fmt.Printf("Sent %d bytes: % X\n", len(binData), binData)
		} else {
			fmt.Println("No match found, sending NOT FOUND")
			_, _ = conn.Write([]byte("NOT FOUND\n"))
		}

		fmt.Println("---")
	}
}
