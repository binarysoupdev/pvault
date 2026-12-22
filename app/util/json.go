package util

import (
	"encoding/json"
	"os"
)

func EncodeJSONFile[T any](obj T, path string, indent string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	w := json.NewEncoder(file)
	w.SetIndent("", "    ")

	return w.Encode(obj)
}

func DecodeJSONFile[T any](path string) (T, error) {
	var obj T

	file, err := os.Open(path)
	if err != nil {
		return obj, err
	}
	defer file.Close()

	return obj, json.NewDecoder(file).Decode(&obj)
}
