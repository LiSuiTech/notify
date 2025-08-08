package db

type WSConfig struct {
	ID   int
	IP   string
	Port int
}

func GetAllConfigs() ([]WSConfig, error) {
	rows, err := DB.Query("SELECT id, ip, port FROM ws_config")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var configs []WSConfig
	for rows.Next() {
		var cfg WSConfig
		rows.Scan(&cfg.ID, &cfg.IP, &cfg.Port)
		configs = append(configs, cfg)
	}
	return configs, nil
}

func AddConfig(ip string, port int) error {
	_, err := DB.Exec("INSERT INTO ws_config (ip, port) VALUES (?, ?)", ip, port)
	return err
}

func DeleteConfig(id int) error {
	_, err := DB.Exec("DELETE FROM ws_config WHERE id=?", id)
	return err
}
