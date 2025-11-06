package main

import (
	"fmt"
	"github.com/fanuc-golang/fanuc-communication/pkg/cnc"
	"log"
)

func main() {
	fmt.Println("=== Fanuc数控机床通信示例 ===")

	// 创建Fanuc CNC实例
	// 替换为您的数控机床实际IP地址
	fanucCNC := cnc.NewFanucSeries0i("nt.bicomoptics.com", 8193)
	//fanucCNC = cnc.NewFanucSeries0i("127.0.0.1", 8193)
	//fanucCNC = cnc.NewFanucSeries0i("192.168.206.1", 9000)
	//fanucCNC = cnc.NewFanucSeries0i("192.168.124.127", 9000)

	// 连接到数控机床
	fmt.Println("正在连接到Fanuc数控机床...")
	result := fanucCNC.ConnectServer()
	if !result.IsSuccess {
		log.Fatalf("连接失败: %s", result.Message)
	}
	fmt.Println("✓ 连接成功")

	// 确保程序结束时断开连接
	defer func() {
		fmt.Println("正在断开连接...")
		r := fanucCNC.DisconnectServer()
		if !r.IsSuccess {
			fmt.Printf("断开连接失败:%s", r.Message)
		} else {
			fmt.Println("✓ 已断开连接")
		}
	}()

	// 示例2: 读取系统信息
	fmt.Println("\n2. 读取系统信息:")
	systemInfoResult := fanucCNC.ReadSystemInfo()
	if systemInfoResult.IsSuccess {
		status := systemInfoResult.Content
		fmt.Printf("✓ 读取系统信息: %s\n", status.String())
	} else {
		fmt.Printf("❌ 读取系统信息失败: %s\n", systemInfoResult.Message)
	}

	fanucCNC.FanucSysInfo = systemInfoResult.Content

	// 示例29: 直接数据读写 (演示用)
	w := fanucCNC.WriteData(7, 10, []byte{0x99})
	if w.IsSuccess {

		fmt.Println("✓ WriteData 成功")

	} else {
		fmt.Printf("❌ WriteData失败，Message:%s ErrorCode:%d\n", w.Message, w.ErrorCode)
	}

	// 示例29: 直接数据读写 (演示用)
	r := fanucCNC.ReadPMCData("K10", 1)
	if r.IsSuccess {
		sizes := r.Content
		fmt.Printf("✓ ReadPMCData: %x\n", sizes)

	} else {
		fmt.Printf("❌ ReadPMCData失败: %s\n", r.Message)
	}

	// 指令是错的，结构体也是错的
	/*	// 示例1: 读取系统信息
		fmt.Println("\n1. 读取系统信息:")
		sysResult := fanucCNC.ReadSystemInfo()
		if sysResult.IsSuccess {
			sysInfo := sysResult.Content
			fmt.Printf("✓ 系统名称: %s\n", sysInfo.SystemName)
			fmt.Printf("✓ 系统版本: %s\n", sysInfo.SystemVersion)
			fmt.Printf("✓ 机床类型: %s\n", sysInfo.MachineType)
			fmt.Printf("✓ 序列号: %s\n", sysInfo.SerialNumber)
			fmt.Printf("✓ 轴数: %d\n", sysInfo.AxisCount)
			fmt.Printf("✓ 主轴数: %d\n", sysInfo.SpindleCount)
			fmt.Printf("✓ 刀具数: %d\n", sysInfo.ToolCount)

			// 输出JSON格式的系统信息
			if jsonData, err := sysInfo.ToJSON(); err == nil {
				fmt.Printf("✓ 系统信息JSON:\n%s\n", jsonData)
			}
		} else {
			fmt.Printf("❌ 读取系统信息失败: %s\n", sysResult.Message)
		}*/

	// 报文不对，后边好像有这个功能
	/*	// 示例2: 读取当前状态
		fmt.Println("\n2. 读取当前运行状态:")
		statusResult := fanucCNC.ReadCurrentStatus()
		if statusResult.IsSuccess {
			status := statusResult.Content
			fmt.Printf("✓ 运行状态: %s\n", status.RunStatus.String())
			fmt.Printf("✓ 工作模式: %s\n", status.WorkMode.String())
			fmt.Printf("✓ 当前程序: %s\n", status.CurrentProgram)
			fmt.Printf("✓ 当前行号: %d\n", status.CurrentLine)
			fmt.Printf("✓ 进给速度: %.2f mm/min\n", status.FeedRate)
			fmt.Printf("✓ 主轴转速: %.0f RPM\n", status.SpindleSpeed)
		} else {
			fmt.Printf("❌ 读取运行状态失败: %s\n", statusResult.Message)
		}
	*/

	// C#和Java的代码没有这个功能
	/*	// 示例3: 读取当前坐标
		fmt.Println("\n3. 读取当前坐标信息:")
		coordResult := fanucCNC.ReadCurrentCoordinates()
		if coordResult.IsSuccess {
			coords := coordResult.Content
			fmt.Printf("✓ 机械坐标: %v\n", coords.MachineCoords)
			fmt.Printf("✓ 工件坐标: %v\n", coords.WorkCoords)
			fmt.Printf("✓ 相对坐标: %v\n", coords.RelativeCoords)
		} else {
			fmt.Printf("❌ 读取坐标信息失败: %s\n", coordResult.Message)
		}*/

	//return

	// 不确定报文对不对0x26，源代码只有两个函数是报警，读取报警状态数据和机床的当前的所有的报警信息
	// 示例4: 读取当前报警
	// 当前报警: SysAlarm[ID:1071, Type:15, Number:0] 集中润滑装置已停止运行 已经改完测试通过
	fmt.Println("\n4. 读取当前报警信息:")
	alarmResult := fanucCNC.ReadCurrentAlarm()
	if alarmResult.IsSuccess {
		alarm := alarmResult.Content
		if alarm.AlarmID != 0 {
			fmt.Printf("⚠️  当前报警: %s\n", alarm.String())
		} else {
			fmt.Println("✓ 当前无报警")
		}
	} else {
		fmt.Printf("❌ 读取报警信息失败: %s\n", alarmResult.Message)
	}

	// 示例5: 读取当前程序 后续可能需要单独处理编码
	fmt.Println("\n5. 读取当前程序:")
	programResult := fanucCNC.ReadCurrentProgram()
	if programResult.IsSuccess {
		fmt.Printf("✓ 当前程序: %s\n", programResult.Content)
	} else {
		fmt.Printf("❌ 读取当前程序失败: %s\n", programResult.Message)
	}

	// 示例6: 读取程序列表
	fmt.Println("\n6. 读取程序列表:")
	listResult := fanucCNC.ReadProgramList()
	if listResult.IsSuccess {
		programs := listResult.Content
		fmt.Printf("✓ 程序总数: %d\n", len(programs))
		fmt.Println("✓ 程序列表:")
		for i, program := range programs {
			if i < 10 { // 只显示前10个程序
				fmt.Printf("   %d. %s\n", i+1, program)
			}
		}
		if len(programs) > 10 {
			fmt.Printf("   ... 还有 %d 个程序\n", len(programs)-10)
		}
	} else {
		fmt.Printf("❌ 读取程序列表失败: %s\n", listResult.Message)
	}

	// 测试没通过，代码有问题，找不到对应的源码
	/*// 示例7: 读取刀具信息
	fmt.Println("\n7. 读取刀具信息:")

	// 读取1号刀具信息
	toolResult := fanucCNC.ReadToolInfo(1)
	if toolResult.IsSuccess {
		tool := toolResult.Content
		fmt.Printf("✓ 刀具1信息: %s\n", tool.String())
		fmt.Printf("   寿命使用率: %.1f%%\n", tool.GetLifePercentage())
		if tool.IsToolWorn() {
			fmt.Printf("   ⚠️  刀具有磨损: %.3f\n", tool.ToolWear)
		}
		if tool.IsToolLifeExpired() {
			fmt.Printf("   ⚠️  刀具寿命已到期!\n")
		}
	} else {
		fmt.Printf("❌ 读取刀具信息失败: %s\n", toolResult.Message)
	}*/

	// 待测试
	/*	// 示例8: 读取所有刀具信息概览
		fmt.Println("\n8. 读取所有刀具信息概览:")
		allToolsResult := fanucCNC.ReadAllToolInfo()
		if allToolsResult.IsSuccess {
			tools := allToolsResult.Content
			fmt.Printf("✓ 刀具总数: %d\n", len(tools))

			wornTools := 0
			expiredTools := 0

			for _, tool := range tools {
				if tool.IsToolWorn() {
					wornTools++
				}
				if tool.IsToolLifeExpired() {
					expiredTools++
				}
			}

			fmt.Printf("✓ 有磨损的刀具: %d把\n", wornTools)
			fmt.Printf("✓ 寿命到期的刀具: %d把\n", expiredTools)

			// 显示前5把刀具的详细信息
			fmt.Println("✓ 前5把刀具详情:")
			for i, tool := range tools {
				if i < 5 {
					fmt.Printf("   T%d: 长度%.3f, 直径%.3f, 寿命%.1f%%\n",
						tool.ToolNumber, tool.ToolLength, tool.ToolDiameter, tool.GetLifePercentage())
				}
			}
		} else {
			fmt.Printf("❌ 读取所有刀具信息失败: %s\n", allToolsResult.Message)
		}
	*/

	// 待测试，没找到对应源码，也没找到demo的按钮
	/*	// 示例9: 读取模态信息
		fmt.Println("\n9. 读取模态信息 (G代码、M代码等):")
		modalResult := fanucCNC.ReadModalData()
		if modalResult.IsSuccess {
			modalData := modalResult.Content
			fmt.Println("✓ 当前模态信息:")
			for key, value := range modalData {
				fmt.Printf("   %s: %s\n", key, value)
			}
		} else {
			fmt.Printf("❌ 读取模态信息失败: %s\n", modalResult.Message)
		}*/

	// 待测试，没找到对应源代码，也没找到demo的按钮
	/*	// 示例10: 读取参数值
		fmt.Println("\n10. 读取系统参数:")
		// 读取一些常用参数（具体参数号根据机床手册确定）
		paramNumbers := []int16{1, 11, 100, 1001} // 示例参数号
		paramNames := []string{"单位设定", "输入单位", "快速倍率", "主轴最高转速"}

		for i, paramNum := range paramNumbers {
			paramResult := fanucCNC.ReadParameterValue(paramNum)
			if paramResult.IsSuccess {
				fmt.Printf("✓ 参数%d (%s): %d\n", paramNum, paramNames[i], paramResult.Content)
			} else {
				fmt.Printf("❌ 读取参数%d失败: %s\n", paramNum, paramResult.Message)
			}
		}*/

	// 示例11: 读取语言设置
	fmt.Println("\n11. 读取系统语言设置:")
	langResult := fanucCNC.ReadLanguage()
	if langResult.IsSuccess {
		fmt.Printf("✓ 系统语言: %s\n", langResult.Content)
		fmt.Printf("✓ 当前文本编码: %s\n", fanucCNC.TextEncoding)
	} else {
		fmt.Printf("❌ 读取语言设置失败: %s\n", langResult.Message)
	}

	// 这俩功能前边都看到过
	/*	// 示例12: 实时监控示例 (运行15秒)
		fmt.Println("\n12. 实时监控示例 (5秒):")
		fmt.Println("监控机床运行状态、坐标变化...")

		startTime := time.Now()
		lastStatus := cnc.CNCRunStatusUnknown

		for time.Since(startTime) < 5*time.Second {
			// 读取运行状态
			statusResult := fanucCNC.ReadCurrentStatus()
			if statusResult.IsSuccess {
				currentStatus := statusResult.Content.RunStatus
				if currentStatus != lastStatus {
					fmt.Printf("⚡ 运行状态变化: %s -> %s (时间: %s)\n",
						lastStatus.String(), currentStatus.String(), time.Now().Format("15:04:05"))
					lastStatus = currentStatus
				}
			}

			// 每5秒显示一次当前坐标
			if int(time.Since(startTime).Seconds())%5 == 0 {
				coordResult := fanucCNC.ReadCurrentCoordinates()
				if coordResult.IsSuccess && len(coordResult.Content.WorkCoords) >= 3 {
					coords := coordResult.Content.WorkCoords
					fmt.Printf("📍 当前工件坐标: X=%.3f, Y=%.3f, Z=%.3f (时间: %s)\n",
						coords[0], coords[1], coords[2], time.Now().Format("15:04:05"))
				}
			}

			time.Sleep(500 * time.Millisecond) // 500ms采样间隔
		}*/

	//	读写参数没找到对应源码和demo的按钮，读写PMC数据已经测试通过
	/*	// 示例13: 参数写入示例 (谨慎操作!)
		fmt.Println("\n13. 参数写入示例 (演示用，实际未执行):")
		fmt.Println("⚠️  注意: 写入参数可能影响机床运行，请谨慎操作!")
		fmt.Println("// 示例代码 (已注释):")
		fmt.Println("// writeResult := fanucCNC.WriteParameterValue(100, 120) // 设置快速倍率为120%")
		fmt.Println("// if writeResult.IsSuccess {")
		fmt.Println("//     fmt.Println(\"✓ 参数写入成功\")")
		fmt.Println("// } else {")
		fmt.Println("//     fmt.Printf(\"❌ 参数写入失败: %s\\n\", writeResult.Message)")
		fmt.Println("// }")

		// 示例14: 测试新增的PMC数据读写方法
		fmt.Println("\n14. 测试PMC数据读写 (演示用):")
		fmt.Println("⚠️  PMC数据操作可能影响机床运行，请谨慎操作!")
		fmt.Println("支持的PMC地址类型: G,F,Y,X,A,R,T,K,C,D,E")
		fmt.Println("// 示例代码 (已注释):")
		fmt.Println("// pmcResult := fanucCNC.ReadPMCData(\"G5\", 4) // 读取G5开始的4字节PMC数据")
		fmt.Println("// if pmcResult.IsSuccess {")
		fmt.Println("//     fmt.Printf(\"PMC数据: %X\\n\", pmcResult.Content)")
		fmt.Println("// }")
		fmt.Println("// ")
		fmt.Println("// writeResult := fanucCNC.WritePMCData(\"Y10\", []byte{0x01, 0x00}) // 写入Y输出")
		fmt.Println("// if writeResult.IsSuccess {")
		fmt.Println("//     fmt.Println(\"PMC写入成功\")")
		fmt.Println("// }")*/

	// 示例15: 系统宏变量读写
	fmt.Println("\n15. 系统宏变量操作:")
	macroResult := fanucCNC.ReadSystemMacroValue(100) // 读取宏变量#100
	if macroResult.IsSuccess {
		fmt.Printf("✓ 宏变量#100: %.3f\n", macroResult.Content)
	} else {
		fmt.Printf("❌ 读取宏变量#100失败: %s\n", macroResult.Message)
	}

	// 写宏变量
	//writeResult := fanucCNC.WriteSystemMacroValue(100, []float64{123.456, 123})
	//if writeResult.IsSuccess {
	//	fmt.Printf("✓ 写宏变量#100成功!")
	//} else {
	//	fmt.Printf("❌ 写宏变量#100失败: %s\n", writeResult.Message)
	//}

	// 批量读取宏变量
	macroArrayResult := fanucCNC.ReadSystemMacroValueArray(100, 5) // 读取#500-#504
	if macroArrayResult.IsSuccess {
		fmt.Printf("✓ 宏变量#500-#504: %v\n", macroArrayResult.Content)
	} else {
		fmt.Printf("❌ 读取宏变量数组失败: %s\n", macroArrayResult.Message)
	}

	fmt.Println("// 写入宏变量示例 (已注释):")
	fmt.Println("// writeResult := fanucCNC.WriteSystemMacroValue(100, []float64{123.456})")

	// 示例16: 主轴转速和进给率读取
	fmt.Println("\n16. 主轴转速和进给倍率:")
	speedFeedResult := fanucCNC.ReadSpindleSpeedAndFeedRate()
	if speedFeedResult.IsSuccess {
		data := speedFeedResult.Content
		fmt.Printf("✓ 主轴转速: %.2f RPM\n", data.SpindleSpeed)
		fmt.Printf("✓ 进给倍率: %.2f%%\n", data.FeedRate)
	} else {
		fmt.Printf("❌ 读取主轴转速和进给倍率失败: %s\n", speedFeedResult.Message)
	}

	// 分别读取进给倍率和主轴倍率
	feedRateResult := fanucCNC.ReadFeedRate()
	if feedRateResult.IsSuccess {
		fmt.Printf("✓ 进给倍率(单独): %d%%\n", feedRateResult.Content)
	}

	spindleRateResult := fanucCNC.ReadSpindleRate()
	if spindleRateResult.IsSuccess {
		fmt.Printf("✓ 主轴倍率(单独): %d%%\n", spindleRateResult.Content)
	}

	// 示例17: 轴负载和主轴负载
	fmt.Println("\n17. 轴负载(伺服负载)和主轴负载:")
	axisLoadResult := fanucCNC.ReadFanucAxisLoad()
	if axisLoadResult.IsSuccess {
		loads := axisLoadResult.Content
		fmt.Printf("✓ 轴负载(伺服负载): ")
		for i, load := range loads {
			fmt.Printf("轴%d:%.1f%% ", i+1, load)
		}
		fmt.Println()
	} else {
		fmt.Printf("❌ 读取轴负载失败: %s\n", axisLoadResult.Message)
	}

	spindleLoadResult := fanucCNC.ReadSpindleLoad()
	if spindleLoadResult.IsSuccess {
		fmt.Printf("✓ 主轴负载: %.1f%%\n", spindleLoadResult.Content)
	} else {
		fmt.Printf("❌ 读取主轴负载失败: %s\n", spindleLoadResult.Message)
	}

	// 示例18: 系统报警详细信息
	fmt.Println("\n18. 系统报警详细信息:")
	systemAlarmResult := fanucCNC.ReadSystemAlarm()
	if systemAlarmResult.IsSuccess {
		alarms := systemAlarmResult.Content
		if len(alarms) == 0 {
			fmt.Println("✓ 当前无系统报警")
		} else {
			fmt.Printf("⚠️  系统报警数量: %d\n", len(alarms))
			for i, alarm := range alarms {
				if i < 5 { // 只显示前5个报警
					fmt.Printf("   %d. %s\n", i+1, alarm.String())
				}
			}
			if len(alarms) > 5 {
				fmt.Printf("   ... 还有 %d 个报警\n", len(alarms)-5)
			}
		}
	} else {
		fmt.Printf("❌ 读取系统报警失败: %s\n", systemAlarmResult.Message)
	}

	// 示例19: 坐标系信息详细读取
	fmt.Println("\n19. 坐标系详细信息:")
	allCoorsResult := fanucCNC.ReadSysAllCoors()
	if allCoorsResult.IsSuccess {
		coords := allCoorsResult.Content
		fmt.Printf("✓ 机械坐标: %v\n", coords.MachineCoords)
		fmt.Printf("✓ 工件坐标: %v\n", coords.WorkCoords)
		fmt.Printf("✓ 相对坐标: %v\n", coords.RelativeCoords)
	} else {
		fmt.Printf("❌ 读取坐标系信息失败: %s\n", allCoorsResult.Message)
	}

	// 示例20: 轴名称和主轴名称
	fmt.Println("\n20. 轴名称和主轴名称:")
	axisNamesResult := fanucCNC.ReadAxisNames()
	if axisNamesResult.IsSuccess {
		fmt.Printf("✓ 轴名称: %v\n", axisNamesResult.Content)
	} else {
		fmt.Printf("❌ 读取轴名称失败: %s\n", axisNamesResult.Message)
	}

	spindleNamesResult := fanucCNC.ReadSpindleNames()
	if spindleNamesResult.IsSuccess {
		fmt.Printf("✓ 主轴名称: %v\n", spindleNamesResult.Content)
	} else {
		fmt.Printf("❌ 读取主轴名称失败: %s\n", spindleNamesResult.Message)
	}

	// 示例21: 系统状态信息综合
	fmt.Println("\n21. 系统状态信息综合:")
	sysStatusResult := fanucCNC.ReadSysStatusInfo()
	if sysStatusResult.IsSuccess {
		status := sysStatusResult.Content
		fmt.Printf("✓ 综合状态信息: %s\n", status.String())
	} else {
		fmt.Printf("❌ 读取系统状态信息失败: %s\n", sysStatusResult.Message)
	}

	// 示例22: 刀具信息综合读取
	fmt.Println("\n22. 刀具信息综合读取:")
	cutterInfosResult := fanucCNC.ReadCutterInfos(12) // 读取前10把刀具
	if cutterInfosResult.IsSuccess {
		cutters := cutterInfosResult.Content
		fmt.Printf("✓ 读取到 %d 把刀具信息\n", len(cutters))
		for i, cutter := range cutters {
			if i < 30 { // 只显示前3把刀具详情
				fmt.Printf("   %s\n", cutter.String())
			}
		}
	} else {
		fmt.Printf("❌ 读取刀具信息失败: %s\n", cutterInfosResult.Message)
	}

	// 当前刀具号
	cutterNumResult := fanucCNC.ReadCutterNumber()
	if cutterNumResult.IsSuccess {
		fmt.Printf("✓ 当前刀具号: T%d\n", cutterNumResult.Content)
	} else {
		fmt.Printf("❌ 读取当前刀具号失败: %s\n", cutterNumResult.Message)
	}

	// 示例23: 时间数据读取
	fmt.Println("\n23. 时间数据读取:")
	timeTypes := []int{0, 1, 2, 3}
	// "总运行时间"（没找到）, "关机时间"（开机时间（00））, "操作时间"（运行时间（01））, "自动运行时间（切削时间（02））"
	//	循环时间（03）
	timeNames := []string{"开机时间", "运行时间", "切削时间", "循环时间"}
	for i, timeType := range timeTypes {
		timeResult := fanucCNC.ReadTimeData(timeType)
		if timeResult.IsSuccess {
			hours := timeResult.Content / 3600
			minutes := (timeResult.Content % 3600) / 60
			fmt.Printf("✓ %s: %d小时%d分钟\n", timeNames[i], hours, minutes)
		} else {
			fmt.Printf("❌ 读取%s失败: %s\n", timeNames[i], timeResult.Message)
		}
	}

	// 示例24: 程序管理
	fmt.Println("\n24. 程序管理:")
	// 读取当前程序状态
	programCurrentResult := fanucCNC.ReadSystemProgramCurrent()
	if programCurrentResult.IsSuccess {
		data := programCurrentResult.Content
		fmt.Printf("✓ 当前程序: %s (行号: %d)\n", data.ProgramName, data.LineNumber)
	} else {
		fmt.Printf("❌ 读取当前程序失败: %s\n", programCurrentResult.Message)
	}

	// 读取程序号
	programNumResult := fanucCNC.ReadProgramNumber()
	if programNumResult.IsSuccess {
		fmt.Printf("✓ 当前程序号: %d\n", programNumResult.Content)
	} else {
		fmt.Printf("❌ 读取当前程序号失败: %s\n", programNumResult.Message)
	}

	// 读取程序列表(整数形式) ai写的原版和后来对比java ai优化的go版本不一样，目前不确定哪个对
	programListResult := fanucCNC.ReadProgramListInt()
	if programListResult.IsSuccess {
		programs := programListResult.Content
		fmt.Printf("✓ 程序列表(前5个): ")
		for i, progNum := range programs {
			if i < 5 {
				fmt.Printf("O%d ", progNum)
			}
		}
		fmt.Printf("(共%d个)\n", len(programs))
	} else {
		fmt.Printf("❌ 读取程序列表(前5个)失败: %s\n", programListResult.Message)
	}

	// 示例25: 工件尺寸
	fmt.Println("\n25. 工件尺寸:")
	workpieceResult := fanucCNC.ReadDeviceWorkPiecesSize()
	if workpieceResult.IsSuccess {
		sizes := workpieceResult.Content
		if len(sizes) >= 3 {
			fmt.Printf("✓ 工件尺寸: X=%.3f, Y=%.3f, Z=%.3f\n", sizes[0], sizes[1], sizes[2])
			fmt.Printf("✓ 工件尺寸数组: %.3f\n", sizes)
		}
	} else {
		fmt.Printf("❌ 读取工件尺寸失败: %s\n", workpieceResult.Message)
	}

	// 示例26: 诊断数据 数据解析不对，下发和收到的报文都是对的
	fmt.Println("\n26. 诊断数据读取:")
	diagnosisResult := fanucCNC.ReadDiagnoss(308, 10, 2) // 读取诊断号200-204，轴1
	if diagnosisResult.IsSuccess {
		fmt.Printf("✓ 诊断数据(200-204): %v\n", diagnosisResult.Content)
	} else {
		fmt.Printf("❌ 读取诊断数据失败: %s\n", diagnosisResult.Message)
	}

	/*	// 示例27: 直接数据读写 (演示用)
		fmt.Println("\n27. 直接数据读写 (演示用):")
		fmt.Println("⚠️  直接数据操作可能影响机床运行，请谨慎操作!")
		fmt.Println("// 示例代码 (已注释):")
		fmt.Println("// dataResult := fanucCNC.ReadData(0x1000, 0, 10) // 读取数据代码0x1000的前10字节")
		fmt.Println("// if dataResult.IsSuccess {")
		fmt.Println("//     fmt.Printf(\"数据: %X\\n\", dataResult.Content)")
		fmt.Println("// }")
		fmt.Println("// ")
		fmt.Println("// writeResult := fanucCNC.WriteData(0x2000, 0, []byte{0x01, 0x02, 0x03})")
		fmt.Println("// if writeResult.IsSuccess {")
		fmt.Println("//     fmt.Println(\"数据写入成功\")")
		fmt.Println("// }")

		// 示例28: 刀具补偿操作 (演示用)
		fmt.Println("\n28. 刀具补偿操作 (演示用):")
		fmt.Println("⚠️  刀具补偿操作会直接影响加工精度，请谨慎操作!")
		fmt.Println("// 刀具补偿写入示例 (已注释):")
		fmt.Println("// result1 := fanucCNC.WriteCutterLengthShapeOffset(1, 150.5)   // T1长度形状补偿")
		fmt.Println("// result2 := fanucCNC.WriteCutterLengthWearOffset(1, 0.05)     // T1长度磨损补偿")
		fmt.Println("// result3 := fanucCNC.WriteCutterRadiusShapeOffset(1, 5.0)     // T1半径形状补偿")
		fmt.Println("// result4 := fanucCNC.WriteCutterRadiusWearOffset(1, 0.02)     // T1半径磨损补偿")
		fmt.Println("// if result1.IsSuccess && result2.IsSuccess && result3.IsSuccess && result4.IsSuccess {")
		fmt.Println("//     fmt.Println(\"✓ T1刀具补偿设置完成\")")
		fmt.Println("// }")

		fmt.Println("\n✓ 综合示例程序执行完成!")
		fmt.Println("💡 提示:")
		fmt.Println("   - 在实际应用中，请根据具体需求选择合适的读取间隔和错误处理策略")
		fmt.Println("   - 写入操作(参数、PMC、宏变量、刀具补偿)请谨慎使用，建议先备份")
		fmt.Println("   - 生产环境建议添加操作权限验证和日志记录")
		fmt.Println("   - 可以根据机床手册调整具体的参数号、地址和功能码")*/

	// 示例29: 读取当前的已加工的零件数量
	fmt.Println("\n29. 读取当前的已加工的零件数量:")
	produceCountResult := fanucCNC.ReadCurrentProduceCount() // 读取宏变量#3901
	if produceCountResult.IsSuccess {
		fmt.Printf("✓ 当前的已加工的零件数量: %d\n", produceCountResult.Content)
	} else {
		fmt.Printf("❌ 读取当前的已加工的零件数量失败: %s\n", produceCountResult.Message)
	}

	// 示例30: 读取期望的加工的零件数量
	fmt.Println("\n30. 读取期望的加工的零件数量:")
	expectProduceCountResult := fanucCNC.ReadExpectProduceCount() // 读取宏变量#3902
	if expectProduceCountResult.IsSuccess {
		fmt.Printf("✓ 期望的加工的零件数量: %d\n", expectProduceCountResult.Content)
	} else {
		fmt.Printf("❌ 读取期望的加工的零件数量失败: %s\n", expectProduceCountResult.Message)
	}

	// 示例31: 读取机床的操作信息列表
	fmt.Println("\n30. 读取机床的操作信息列表:")
	operatorMessageResult := fanucCNC.ReadOperatorMessage()
	if operatorMessageResult.IsSuccess {
		fmt.Printf("✓ 机床的操作信息列表: %+v\n", operatorMessageResult.Content)
	} else {
		fmt.Printf("❌ 读取机床的操作信息列表失败: %s\n", operatorMessageResult.Message)
	}

	return

}
