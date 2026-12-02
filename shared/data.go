package shared

import (
	"io"
	"log"
	"os"
	"strings"
)

func ReadDataWithFunc[T any](path string, fn func(d string) T) T {
	if !strings.HasSuffix(path, "data.txt") {
		path += "/data.txt"
	}

	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("unable to open file: %v", err)
	}

	data, err := io.ReadAll(file)
	if err != nil {
		log.Fatalf("unable to read file: %v", err)
	}

	return fn(string(data))
}

func ReadData(path string) []string {
	return ReadDataWithFunc(path, func(d string) []string {
		result := []string{}
		for _, r := range strings.Split(string(d), "\n") {
			if len(r) <= 0 {
				continue
			}

			result = append(result, r)
		}

		return result
	})
}

func ReadDataAsString(path string) string {
	return ReadDataWithFunc(path, func(d string) string {
		return d
	})
}
