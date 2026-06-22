package config

import (
	"os"
	"strings"
)

// 構造体 Config はアプリで使う環境変数をまとめる
type Config struct {
	// LINE の送信に使うアクセストークン
	LineChannelAccessToken string
	// LINE チャネルの秘密鍵
	LineChannelSecret string
	// 通知先のユーザー ID
	LineUserID string
	// OpenWeather API を呼ぶためのキー
	OpenWeatherAPIKey string
}

// 関数 Load は環境変数を読み込み、足りない項目を一覧で返す
func Load() (Config, []string) {
	// ローカル実行では .env を読む。GitHub Actions では Secrets が環境変数として入る。
	loadDotEnv(".env")

	// 各環境変数を取得して Config に詰める
	cfg := Config{
		LineChannelAccessToken: os.Getenv("LINE_CHANNEL_ACCESS_TOKEN"),
		LineChannelSecret:      os.Getenv("LINE_CHANNEL_SECRET"),
		LineUserID:             os.Getenv("LINE_USER_ID"),
		OpenWeatherAPIKey:      os.Getenv("OPENWEATHER_API_KEY"),
	}

	// 未設定の項目を後で表示できるように集める
	missing := make([]string, 0, 4)
	if cfg.LineChannelAccessToken == "" {
		missing = append(missing, "LINE_CHANNEL_ACCESS_TOKEN")
	}
	if cfg.LineChannelSecret == "" {
		missing = append(missing, "LINE_CHANNEL_SECRET")
	}
	if cfg.LineUserID == "" {
		missing = append(missing, "LINE_USER_ID")
	}
	if cfg.OpenWeatherAPIKey == "" {
		missing = append(missing, "OPENWEATHER_API_KEY")
	}

	// 設定内容と不足項目の両方を返す
	return cfg, missing
}

func loadDotEnv(path string) {
	// .env がない環境でも動かしたいので、読めなければ何もしない。
	content, err := os.ReadFile(path)
	if err != nil {
		return
	}

	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		// 空行とコメント行は設定として扱わない。
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// KEY=VALUE の形だけを環境変数として読む。
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		// すでにOS側に設定されている値を .env で上書きしない。
		if key == "" || os.Getenv(key) != "" {
			continue
		}

		_ = os.Setenv(key, value)
	}
}
