package db

func SaveAlarm(message string) error {
	_, err := DB.Exec("INSERT INTO alarm_data (message) VALUES (?)", message)
	return err
}

func DeleteOldAlarmData() error {
	_, err := DB.Exec(`DELETE FROM alarm_data WHERE created_at < datetime('now', '-7 days')`)
	return err
}
