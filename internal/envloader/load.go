package envloader

import "github.com/joho/godotenv"

func LoadFile(path string) (map[string]string, error) {
	return godotenv.Read(path)
}
