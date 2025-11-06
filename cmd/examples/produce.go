package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// 打开日志文件
	file, err := os.Open("cmd/examples/log.txt") // 替换成你的文件名
	if err != nil {
		panic(err)
	}
	defer file.Close()

	sendReceiveMap := make(map[string]string)
	var lastSend string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)

		if strings.Contains(line, "send:") {
			// 提取 send 后面的内容
			parts := strings.SplitN(line, "send:", 2)
			if len(parts) == 2 {
				lastSend = strings.TrimSpace(parts[1])
			}
		} else if strings.Contains(line, "receive:") && lastSend != "" {
			// 提取 receive 后面的内容
			parts := strings.SplitN(line, "receive:", 2)
			if len(parts) == 2 {
				receiveData := strings.TrimSpace(parts[1])
				sendReceiveMap[lastSend] = receiveData
				lastSend = "" // 重置，防止重复匹配
			}
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	// 输出结果
	for k, v := range sendReceiveMap {
		fmt.Printf("send: %s\nreceive: %s\n\n", k, v)
	}
}
