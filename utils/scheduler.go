package utils

import (
	"log"
	"time"
)

func StartDailyCleanup(cleanFunc func() error) {
	go func() {
		for {
			time.Sleep(24 * time.Hour)
			if err := cleanFunc(); err != nil {
				log.Println("清理历史数据失败:", err)
			}
		}
	}()
}
