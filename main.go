package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	go func() {
		endpoints := extractConfigurationFromFile("./endpoints.txt")

		for {
			testEndpoints(endpoints)
			time.Sleep(1 * time.Second)
		}

	}()

	createHttpServer()
}

func testEndpoints(config AppConfig) {
	for _, endpoint := range config.Endpoints {
		for i := 0; i < int(config.Tries); i++ {
			response, err := http.Get(endpoint)

			if err != nil {
				fmt.Println("\033[0;31mRequest failed\033[0m")
				continue
			}

			statusCode := response.StatusCode

			if statusCode >= http.StatusOK && statusCode < http.StatusMultipleChoices {
				fmt.Println("\033[0;32mEndpoint is working\033[0m")
				logEndpointState(endpoint, true)
				continue
			}

			fmt.Println("\033[0;31mEndpoint isn't working\033[0m")
			logEndpointState(endpoint, false)
		}
	}
}

func createHttpServer() {
	http.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Header().Add("Content-Type", "application/json")

		body, _ := json.Marshal(map[string]string{
			"message": "Hello!",
		})

		w.Write(body)
	})

	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatal(err)
	}
}

func extractConfigurationFromFile(path string) AppConfig {

	var config AppConfig

	endpoints := []string{}

	file, err := os.Open(path)

	defer func() {
		if err := file.Close(); err != nil {
			os.Exit(1)
		}
	}()

	if err != nil {
		log.Fatal(err)
	}

	rd := bufio.NewReader(file)
	isFirstLine := true

	for {
		if isFirstLine {
			line, err := rd.ReadString('\n')

			if !strings.HasPrefix(line, "tries=") {
				log.Fatal("Invalid file format")
			}

			triesAsString := strings.TrimSpace(strings.Split(line, "tries=")[1])
			tries, err := strconv.ParseInt(triesAsString, 10, 64)

			if err != nil {
				log.Fatal("Tries must be a number", err)
			}

			config.Tries = tries
			isFirstLine = false
			continue
		}

		line, err := rd.ReadString('\n')

		endpoints = append(endpoints, strings.Trim(line, "\n"))

		if err == io.EOF {
			break
		}

	}

	config.Endpoints = endpoints

	return config
}

func logEndpointState(endpoint string, working bool) {
	file, err := os.OpenFile("./logs.txt", os.O_CREATE|os.O_RDWR|os.O_APPEND, 0666)

	if err != nil {
		log.Fatal(err)
	}

	timestamp := time.Now().Format("02/01/2006 15:04:05")

	if working {
		file.WriteString(timestamp + " - Endpoint " + endpoint + " is working!\n")
		return
	}

	file.WriteString(timestamp + " - Endpoint " + endpoint + " is not working!\n")

}

type AppConfig struct {
	Tries     int64
	Endpoints []string
}
