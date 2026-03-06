package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

func main() {
	//enter ip address
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter the IP address to ping: ")
	ipaddr, _ := reader.ReadString('\n')
	ipaddr = strings.TrimSpace(ipaddr)

	//enter ping count
	fmt.Print("Enter ping count (number of packets): ")
	pingcnt, _ := reader.ReadString('\n')
	pingcnt = strings.TrimSpace(pingcnt)

	//enter timer
	fmt.Print("Enter interval (seconds for Linux/Mac, milliseconds for Windows): ")
	timerStr, _ := reader.ReadString('\n')
	timerStr = strings.TrimSpace(timerStr)

	//construct the command to ping address with num of packets
	//and by os type
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		// Convert seconds to milliseconds for Windows
		timerMs := convertToMilliseconds(timerStr)
		cmd = exec.Command("ping", "-n", pingcnt, ipaddr, "-w", timerMs)
	} else {
		// Unix-like systems use seconds
		cmd = exec.Command("ping", "-c", pingcnt, ipaddr, "-i", timerStr)
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

}

func convertToMilliseconds(seconds string) string {
	sec, err := strconv.ParseFloat(seconds, 64)
	if err != nil {
		fmt.Println("Invalid timer value, using default 1000ms")
		return "1000"
	}
	ms := int(sec * 1000)
	return strconv.Itoa(ms)
}
