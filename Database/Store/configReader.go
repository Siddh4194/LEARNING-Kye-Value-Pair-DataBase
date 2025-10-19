package store

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

	func ReadKeyFromConfig(key string) (string,error) {
		cwd, _ := os.Getwd()
		path := filepath.Join(cwd,"config","database.conf");
		log.Println("Config file path:", path)
		file,err := os.Open(path);
		if  err != nil {
			return "", fmt.Errorf("Error opening config file: %v", err)
		}

		defer file.Close()

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()
			var k, v string
			if _, err := fmt.Sscanf(line, "%s %s", &k, &v); err != nil {
				continue
			}
			if k == key {
				return v,nil
			}
		}
		return "",errors.New("Key not found in config")
	}