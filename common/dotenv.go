package common

import "github.com/joho/godotenv"

func MustLoadDotEnv() {
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}
}
