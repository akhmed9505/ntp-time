package main

import (
	"fmt"
	"os"
	"time"

	"github.com/beevik/ntp"
)

// GetNTPTime returns the current time from a remote NTP server. 
func GetNTPTime(server string) (time.Time, error) {
	return ntp.Time(server)
}

func main() {
	ntpServer := "0.beevik-ntp.pool.ntp.org"

	currTime, err := GetNTPTime(ntpServer)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error getting current time:", err)
		os.Exit(1)
	}
	fmt.Printf("Current time: \n%s", currTime.Format(time.DateTime))
}