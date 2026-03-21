package parser

import (
	"encoding/json"
	"strconv"
	"strings"
)

func ParsingPortRange(s string) (int, int, error) {
	// "10000-10000"
	str := strings.Split(s, "-")

	min, err := strconv.Atoi(str[0])
	max, err := strconv.Atoi(str[1])

	return min, max, err
}

func ConvertToJSON[T any](data string) (T, error) {
	var result T

	err := json.Unmarshal([]byte(data), &result)

	if err != nil {
		return result, err
	}

	return result, nil
}

func BytesToString(data []byte) string {
    return string(data)
}