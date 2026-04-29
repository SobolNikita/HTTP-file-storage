package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func printMenu() {
	fmt.Println("╔═════════════════════════════════════╗")
	fmt.Println("║      HTTP FILE STORAGE CLIENT       ║")
	fmt.Println("╠═════════════════════════════════════╣")
	fmt.Println("║  1. GET    - Read file              ║")
	fmt.Println("║  2. PUT    - Rewrite file           ║")
	fmt.Println("║  3. POST   - Append to file         ║")
	fmt.Println("║  4. DELETE - Delete file            ║")
	fmt.Println("║  5. COPY   - Copy file              ║")
	fmt.Println("║  6. MOVE   - Move file              ║")
	fmt.Println("║  0. EXIT                            ║")
	fmt.Println("╚═════════════════════════════════════╝")
}

func readInput(reader *bufio.Reader, prompt string) (string, error) {
	fmt.Print(prompt)

	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	input = strings.TrimSpace(input)
	input = strings.TrimSuffix(input, "\r\n")
	input = strings.TrimSuffix(input, "\r")
	input = strings.TrimSuffix(input, "\n")

	return input, nil
}

func printResp(resp *http.Response) {
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading body:", err)
		return
	}

	fmt.Println("Status:", resp.Status)
	fmt.Println("Content-Length:", resp.Header.Get("Content-Length"))
	fmt.Println("Content-Type:", resp.Header.Get("Content-Type"))

	if len(bodyBytes) == 0 {
		fmt.Println("Body: <empty>")
	} else {
		fmt.Println("Body:")
		fmt.Println(string(bodyBytes))
	}
}

func doRequest(client *http.Client, req *http.Request) {
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Request error:", err)
		return
	}
	defer resp.Body.Close()

	printResp(resp)
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	port, err := readInput(reader, "Enter port: ")
	if err != nil {
		fmt.Println("Input error:", err)
		return
	}

	apiPath := "http://localhost:" + port + "/api/v1/files/"

	for {
		fmt.Println()
		printMenu()

		choice, err := readInput(reader, "Select action: ")
		if err != nil {
			fmt.Println("Input error:", err)
			continue
		}

		fmt.Println()

		switch choice {
		case "1":
			fmt.Println(">> You selected GET - Read file")

			path, err := readInput(reader, "Enter filepath: ")
			if err != nil {
				fmt.Println("Input error:", err)
				continue
			}

			fullPath := apiPath + path

			req, err := http.NewRequest(http.MethodGet, fullPath, nil)
			if err != nil {
				fmt.Println("Request creation error:", err)
				continue
			}

			doRequest(client, req)

		case "2":
			fmt.Println(">> You selected PUT - Rewrite file")

			path, err := readInput(reader, "Enter filepath: ")
			if err != nil {
				fmt.Println("Input error:", err)
				continue
			}

			content, err := readInput(reader, "Enter new content: ")
			if err != nil {
				fmt.Println("Input error:", err)
				continue
			}

			fullPath := apiPath + path

			req, err := http.NewRequest(http.MethodPut, fullPath, strings.NewReader(content))
			if err != nil {
				fmt.Println("Request creation error:", err)
				continue
			}
			req.Header.Set("Content-Type", "text/plain")

			doRequest(client, req)

		case "3":
			fmt.Println(">> You selected POST - Append to file")

			path, err := readInput(reader, "Enter filepath: ")
			if err != nil {
				fmt.Println("Input error:", err)
				continue
			}

			content, err := readInput(reader, "Enter content to append: ")
			if err != nil {
				fmt.Println("Input error:", err)
				continue
			}

			fullPath := apiPath + path

			req, err := http.NewRequest(http.MethodPost, fullPath, strings.NewReader(content))
			if err != nil {
				fmt.Println("Request creation error:", err)
				continue
			}
			req.Header.Set("Content-Type", "text/plain")

			doRequest(client, req)

		case "4":
			fmt.Println(">> You selected DELETE - Delete file")

			path, err := readInput(reader, "Enter filepath: ")
			if err != nil {
				fmt.Println("Input error:", err)
				continue
			}

			fullPath := apiPath + path

			req, err := http.NewRequest(http.MethodDelete, fullPath, nil)
			if err != nil {
				fmt.Println("Request creation error:", err)
				continue
			}

			doRequest(client, req)

		case "5":
			fmt.Println(">> You selected COPY - Copy file")

			path, err := readInput(reader, "Enter source filepath: ")
			if err != nil {
				fmt.Println("Input error:", err)
				continue
			}

			dst, err := readInput(reader, "Enter destination filepath: ")
			if err != nil {
				fmt.Println("Input error:", err)
				continue
			}

			fullPath := apiPath + path

			req, err := http.NewRequest("COPY", fullPath, nil)
			if err != nil {
				fmt.Println("Request creation error:", err)
				continue
			}
			req.Header.Set("Destination", dst)

			doRequest(client, req)

		case "6":
			fmt.Println(">> You selected MOVE - Move file")

			path, err := readInput(reader, "Enter source filepath: ")
			if err != nil {
				fmt.Println("Input error:", err)
				continue
			}

			dst, err := readInput(reader, "Enter destination filepath: ")
			if err != nil {
				fmt.Println("Input error:", err)
				continue
			}

			fullPath := apiPath + path

			req, err := http.NewRequest("MOVE", fullPath, nil)
			if err != nil {
				fmt.Println("Request creation error:", err)
				continue
			}
			req.Header.Set("Destination", dst)

			doRequest(client, req)

		case "0":
			fmt.Println("Exiting program...")
			return

		default:
			fmt.Println("Invalid choice. Try again.")
		}

		fmt.Println("\nPress Enter to continue...")
		_, _ = reader.ReadString('\n')
	}
}
