package storage

import "os"

type Config struct {
	AccountID       string
	AccessKeyID     string
	SecretAccessKey string
	Bucket          string
}

func LoadConfig() Config {

	return Config{

		AccountID: os.Getenv("R2_ACCOUNT_ID"),

		AccessKeyID: os.Getenv("R2_ACCESS_KEY_ID"),

		SecretAccessKey: os.Getenv("R2_SECRET_ACCESS_KEY"),

		Bucket: os.Getenv("R2_BUCKET_NAME"),
	}

}
